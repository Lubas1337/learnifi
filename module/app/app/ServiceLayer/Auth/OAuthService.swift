//
//  OAuthService.swift
//  app
//

import AuthenticationServices
import Foundation

final class OAuthService: NSObject {

    static let shared = OAuthService()

    private let client = APIClient.shared
    private let keychain = KeychainService.shared

    // MARK: - Sign in with Apple

    func signInWithApple() async throws -> TokenPairResponse {
        let result = try await withCheckedThrowingContinuation { (continuation: CheckedContinuation<ASAuthorization, Error>) in
            let provider = ASAuthorizationAppleIDProvider()
            let request = provider.createRequest()
            request.requestedScopes = [.email, .fullName]

            let delegate = AppleSignInDelegate(continuation: continuation)
            let controller = ASAuthorizationController(authorizationRequests: [request])
            controller.delegate = delegate

            // Retain delegate until completion
            objc_setAssociatedObject(controller, "delegate", delegate, .OBJC_ASSOCIATION_RETAIN)

            controller.performRequests()
        }

        guard let credential = result.credential as? ASAuthorizationAppleIDCredential,
              let identityTokenData = credential.identityToken,
              let identityToken = String(data: identityTokenData, encoding: .utf8) else {
            throw OAuthError.missingCredential
        }

        // Отправляем identity token на backend
        let endpoint = APIEndpoint(
            method: .post,
            path: "auth/apple/callback",
            body: AppleTokenRequest(identityToken: identityToken, authorizationCode: credential.authorizationCode.flatMap { String(data: $0, encoding: .utf8) })
        )

        let tokenPair: TokenPairResponse = try await client.request(endpoint)
        keychain.accessToken = tokenPair.accessToken
        keychain.refreshToken = tokenPair.refreshToken

        return tokenPair
    }

    // MARK: - Sign in with Google

    func signInWithGoogle() async throws -> TokenPairResponse {
        let authURL = APIConfig.baseURL.appendingPathComponent("auth/google")

        // Callback scheme — нужно зарегистрировать в Info.plist
        let callbackScheme = "app"

        let callbackURL = try await withCheckedThrowingContinuation { (continuation: CheckedContinuation<URL, Error>) in
            let session = ASWebAuthenticationSession(
                url: authURL,
                callbackURLScheme: callbackScheme
            ) { callbackURL, error in
                if let error {
                    continuation.resume(throwing: error)
                } else if let callbackURL {
                    continuation.resume(returning: callbackURL)
                } else {
                    continuation.resume(throwing: OAuthError.noCallback)
                }
            }

            session.prefersEphemeralWebBrowserSession = true
            session.start()
        }

        // Парсим токены из callback URL
        guard let components = URLComponents(url: callbackURL, resolvingAgainstBaseURL: false),
              let accessToken = components.queryItems?.first(where: { $0.name == "access_token" })?.value,
              let refreshToken = components.queryItems?.first(where: { $0.name == "refresh_token" })?.value,
              let expiresInString = components.queryItems?.first(where: { $0.name == "expires_in" })?.value,
              let expiresIn = Int(expiresInString) else {
            throw OAuthError.invalidCallback
        }

        let tokenPair = TokenPairResponse(accessToken: accessToken, refreshToken: refreshToken, expiresIn: expiresIn)
        keychain.accessToken = tokenPair.accessToken
        keychain.refreshToken = tokenPair.refreshToken

        return tokenPair
    }
}

// MARK: - Apple Sign In Delegate

private final class AppleSignInDelegate: NSObject, ASAuthorizationControllerDelegate {
    let continuation: CheckedContinuation<ASAuthorization, Error>

    init(continuation: CheckedContinuation<ASAuthorization, Error>) {
        self.continuation = continuation
    }

    func authorizationController(controller: ASAuthorizationController, didCompleteWithAuthorization authorization: ASAuthorization) {
        continuation.resume(returning: authorization)
    }

    func authorizationController(controller: ASAuthorizationController, didCompleteWithError error: Error) {
        continuation.resume(throwing: error)
    }
}

// MARK: - Models

private struct AppleTokenRequest: Encodable {
    let identityToken: String
    let authorizationCode: String?
}

// MARK: - OAuthError

enum OAuthError: LocalizedError {
    case missingCredential
    case noCallback
    case invalidCallback
    case cancelled

    var errorDescription: String? {
        switch self {
        case .missingCredential:
            return "Failed to get Apple credentials"
        case .noCallback:
            return "No response from authentication"
        case .invalidCallback:
            return "Invalid authentication response"
        case .cancelled:
            return "Sign in was cancelled"
        }
    }
}

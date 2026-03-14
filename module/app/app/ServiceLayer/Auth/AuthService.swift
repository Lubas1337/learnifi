//
//  AuthService.swift
//  app
//

import Foundation

final class AuthService: AuthServiceProtocol {

    static let shared = AuthService()

    private let client: APIClient
    private let keychain: KeychainService
    private let refreshLock = NSLock()
    private var isRefreshing = false

    init(client: APIClient = .shared, keychain: KeychainService = .shared) {
        self.client = client
        self.keychain = keychain
    }

    func login(email: String, password: String) async throws -> UserResponse {
        let endpoint = APIEndpoint(
            method: .post,
            path: "auth/login",
            body: LoginRequest(email: email, password: password)
        )

        let tokenPair: TokenPairResponse = try await client.request(endpoint)
        saveTokens(tokenPair)

        return try await me()
    }

    func register(email: String, password: String) async throws -> UserResponse {
        let endpoint = APIEndpoint(
            method: .post,
            path: "auth/register",
            body: RegisterRequest(email: email, password: password)
        )

        let tokenPair: TokenPairResponse = try await client.request(endpoint)
        saveTokens(tokenPair)

        return try await me()
    }

    func refresh() async throws {
        guard let refreshToken = keychain.refreshToken else {
            throw APIError.unauthorized
        }

        let endpoint = APIEndpoint(
            method: .post,
            path: "auth/refresh",
            body: RefreshRequest(refreshToken: refreshToken)
        )

        let tokenPair: TokenPairResponse = try await client.request(endpoint)
        saveTokens(tokenPair)
    }

    func logout() async throws {
        let endpoint = APIEndpoint(
            method: .post,
            path: "auth/logout"
        )

        // Best-effort: очищаем Keychain даже если запрос упал
        defer { keychain.clearAll() }

        try? await client.requestVoid(endpoint)
    }

    func me() async throws -> UserResponse {
        let endpoint = APIEndpoint(
            method: .get,
            path: "auth/me"
        )

        return try await client.request(endpoint)
    }

    func forgotPassword(email: String) async throws {
        let endpoint = APIEndpoint(
            method: .post,
            path: "auth/forgot-password",
            body: ForgotPasswordRequest(email: email)
        )

        try await client.requestVoid(endpoint)
    }

    func resetPassword(token: String, newPassword: String) async throws {
        let endpoint = APIEndpoint(
            method: .post,
            path: "auth/reset-password",
            body: ResetPasswordRequest(token: token, newPassword: newPassword)
        )

        try await client.requestVoid(endpoint)
    }

    /// Попытка auto-refresh при 401. Возвращает `true` если refresh успешен.
    func attemptRefresh() async -> Bool {
        refreshLock.lock()
        guard !isRefreshing else {
            refreshLock.unlock()
            return false
        }
        isRefreshing = true
        refreshLock.unlock()

        defer {
            refreshLock.lock()
            isRefreshing = false
            refreshLock.unlock()
        }

        do {
            try await refresh()
            return true
        } catch {
            return false
        }
    }

    // MARK: - Private

    private func saveTokens(_ tokenPair: TokenPairResponse) {
        keychain.accessToken = tokenPair.accessToken
        keychain.refreshToken = tokenPair.refreshToken
    }
}

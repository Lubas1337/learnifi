//
//  WelcomeViewModel.swift
//  app
//

import SwiftUI

@MainActor
@Observable
final class WelcomeViewModel {
    var errorMessage: String?
    var isOAuthLoading = false

    @ObservationIgnored
    weak var coordinator: AppCoordinator?

    @ObservationIgnored
    private let oauthService = OAuthService.shared

    func onLoginTap() {
        coordinator?.showLogin()
    }

    func onCreateAccountTap() {
        coordinator?.showRegister()
    }

    func onAppleSignInTap() {
        Task {
            isOAuthLoading = true
            do {
                _ = try await oauthService.signInWithApple()
                coordinator?.onLoginSuccess()
            } catch {
                errorMessage = error.localizedDescription
            }
            isOAuthLoading = false
        }
    }

    func onGoogleSignInTap() {
        Task {
            isOAuthLoading = true
            do {
                _ = try await oauthService.signInWithGoogle()
                coordinator?.onLoginSuccess()
            } catch {
                errorMessage = error.localizedDescription
            }
            isOAuthLoading = false
        }
    }
}

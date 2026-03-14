//
//  LoginViewModel.swift
//  app
//

import SwiftUI

@MainActor
@Observable
final class LoginViewModel {

    var email = ""
    var password = ""
    var errorMessage: String?
    var isLoading = false

    @ObservationIgnored
    weak var coordinator: AppCoordinator?

    @ObservationIgnored
    private let authService: AuthServiceProtocol = AuthService.shared

    var isFormValid: Bool {
        !email.trimmingCharacters(in: .whitespaces).isEmpty && !password.isEmpty
    }

    func onLoginTap() async {
        guard isFormValid else { return }

        isLoading = true
        errorMessage = nil

        do {
            _ = try await authService.login(
                email: email.trimmingCharacters(in: .whitespaces).lowercased(),
                password: password
            )
            coordinator?.onLoginSuccess()
        } catch {
            errorMessage = error.localizedDescription
        }

        isLoading = false
    }

    func onForgotPasswordTap() {
        coordinator?.showForgotPassword()
    }

    func onBackTap() {
        coordinator?.showWelcome()
    }
}

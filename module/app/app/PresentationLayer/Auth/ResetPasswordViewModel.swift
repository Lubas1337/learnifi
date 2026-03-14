//
//  ResetPasswordViewModel.swift
//  app
//

import SwiftUI

@MainActor
@Observable
final class ResetPasswordViewModel {

    var token = ""
    var newPassword = ""
    var confirmPassword = ""
    var errorMessage: String?
    var isLoading = false
    var isSuccess = false

    @ObservationIgnored
    weak var coordinator: AppCoordinator?

    @ObservationIgnored
    private let authService: AuthServiceProtocol = AuthService.shared

    var isFormValid: Bool {
        !token.isEmpty
            && newPassword.count >= 8
            && newPassword.count <= 72
            && newPassword == confirmPassword
    }

    var passwordError: String? {
        guard !newPassword.isEmpty else { return nil }
        if newPassword.count < 8 { return "At least 8 characters" }
        if newPassword.count > 72 { return "Maximum 72 characters" }
        return nil
    }

    var confirmPasswordError: String? {
        guard !confirmPassword.isEmpty else { return nil }
        if confirmPassword != newPassword { return "Passwords don't match" }
        return nil
    }

    func onSubmitTap() async {
        guard isFormValid else { return }

        isLoading = true
        errorMessage = nil

        do {
            try await authService.resetPassword(token: token, newPassword: newPassword)
            isSuccess = true
        } catch {
            errorMessage = error.localizedDescription
        }

        isLoading = false
    }

    func onBackToLoginTap() {
        coordinator?.showLogin()
    }

    func onBackTap() {
        coordinator?.showLogin()
    }
}

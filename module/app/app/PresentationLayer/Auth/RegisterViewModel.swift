//
//  RegisterViewModel.swift
//  app
//

import SwiftUI

@MainActor
@Observable
final class RegisterViewModel {

    var email = ""
    var password = ""
    var confirmPassword = ""
    var errorMessage: String?
    var isLoading = false

    @ObservationIgnored
    weak var coordinator: AppCoordinator?

    @ObservationIgnored
    private let authService: AuthServiceProtocol = AuthService.shared

    var isFormValid: Bool {
        let trimmedEmail = email.trimmingCharacters(in: .whitespaces)
        return !trimmedEmail.isEmpty
            && password.count >= 8
            && password.count <= 72
            && password == confirmPassword
    }

    var passwordError: String? {
        guard !password.isEmpty else { return nil }
        if password.count < 8 { return "At least 8 characters" }
        if password.count > 72 { return "Maximum 72 characters" }
        return nil
    }

    var confirmPasswordError: String? {
        guard !confirmPassword.isEmpty else { return nil }
        if confirmPassword != password { return "Passwords don't match" }
        return nil
    }

    func onRegisterTap() async {
        guard isFormValid else { return }

        isLoading = true
        errorMessage = nil

        do {
            _ = try await authService.register(
                email: email.trimmingCharacters(in: .whitespaces).lowercased(),
                password: password
            )
            coordinator?.onLoginSuccess()
        } catch {
            errorMessage = error.localizedDescription
        }

        isLoading = false
    }

    func onBackTap() {
        coordinator?.showWelcome()
    }
}

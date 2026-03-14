//
//  ForgotPasswordViewModel.swift
//  app
//

import SwiftUI

@MainActor
@Observable
final class ForgotPasswordViewModel {

    var email = ""
    var errorMessage: String?
    var isLoading = false
    var isSuccess = false

    @ObservationIgnored
    weak var coordinator: AppCoordinator?

    @ObservationIgnored
    private let authService: AuthServiceProtocol = AuthService.shared

    var isFormValid: Bool {
        !email.trimmingCharacters(in: .whitespaces).isEmpty
    }

    func onSubmitTap() async {
        guard isFormValid else { return }

        isLoading = true
        errorMessage = nil

        do {
            try await authService.forgotPassword(
                email: email.trimmingCharacters(in: .whitespaces).lowercased()
            )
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

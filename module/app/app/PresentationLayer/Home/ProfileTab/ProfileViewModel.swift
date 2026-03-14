//
//  ProfileViewModel.swift
//  app
//

import SwiftUI

@MainActor
@Observable
final class ProfileViewModel {

    var user: UserResponse?
    var isLoading = false
    var errorMessage: String?

    @ObservationIgnored
    weak var coordinator: AppCoordinator?

    @ObservationIgnored
    private let authService: AuthServiceProtocol = AuthService.shared

    func loadProfile() async {
        isLoading = true
        do {
            user = try await authService.me()
        } catch {
            errorMessage = error.localizedDescription
        }
        isLoading = false
    }

    func onLogoutTap() async {
        await coordinator?.logout()
    }

    var initials: String {
        guard let email = user?.email else { return "?" }
        return String(email.prefix(1)).uppercased()
    }

    var memberSince: String {
        guard let date = user?.createdAt else { return "" }
        let formatter = DateFormatter()
        formatter.dateStyle = .medium
        return formatter.string(from: date)
    }
}

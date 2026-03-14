//
//  AppCoordinator.swift
//  app
//

import SwiftUI

@MainActor
@Observable
final class AppCoordinator {
    enum Route: Equatable {
        case splash
        case serviceUnavailable
        case welcome
        case login
        case register
        case forgotPassword
        case resetPassword
        case home
    }

    var route: Route = .splash

    private let healthCheckService = HealthCheckService()
    private let authService = AuthService.shared
    private let keychain = KeychainService.shared
    private let minimumSplashDuration: UInt64 = 1_500_000_000 // 1.5s

    func performHealthCheck() async {
        route = .splash
        async let healthResult = healthCheckService.checkLiveness()
        async let minimumDelay: Void = Task.sleep(nanoseconds: minimumSplashDuration)

        let isAlive = await healthResult
        _ = try? await minimumDelay

        if isAlive {
            if keychain.isLoggedIn {
                let refreshed = await authService.attemptRefresh()
                route = refreshed ? .home : .welcome
            } else {
                route = .welcome
            }
        } else {
            route = .serviceUnavailable
        }
    }

    func retry() async {
        await performHealthCheck()
    }

    // MARK: - Navigation

    func showLogin() {
        route = .login
    }

    func showRegister() {
        route = .register
    }

    func showWelcome() {
        route = .welcome
    }

    func showForgotPassword() {
        route = .forgotPassword
    }

    func showResetPassword() {
        route = .resetPassword
    }

    func onLoginSuccess() {
        route = .home
    }

    func logout() async {
        try? await authService.logout()
        route = .welcome
    }
}

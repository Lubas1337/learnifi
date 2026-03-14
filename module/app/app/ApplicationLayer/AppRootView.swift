//
//  AppRootView.swift
//  app
//

import SwiftUI

struct AppRootView: View {
    @State var coordinator: AppCoordinator

    var body: some View {
        ZStack {
            Color.black.ignoresSafeArea()

            routeContent
        }
        .animation(.easeInOut(duration: 0.5), value: coordinator.route)
        .task {
            await coordinator.performHealthCheck()
        }
    }

    @ViewBuilder
    private var routeContent: some View {
        switch coordinator.route {
        case .splash:
            SplashView()
                .transition(.opacity)
        case .serviceUnavailable:
            ServiceUnavailableView {
                Task { await coordinator.retry() }
            }
            .transition(.opacity)
        case .welcome:
            WelcomeView(coordinator: coordinator)
                .transition(.opacity.combined(with: .scale(scale: 1.05)))
        case .login:
            LoginView(coordinator: coordinator)
                .transition(.opacity.combined(with: .move(edge: .trailing)))
        case .register:
            RegisterView(coordinator: coordinator)
                .transition(.opacity.combined(with: .move(edge: .trailing)))
        case .forgotPassword:
            ForgotPasswordView(coordinator: coordinator)
                .transition(.opacity.combined(with: .move(edge: .trailing)))
        case .resetPassword:
            ResetPasswordView(coordinator: coordinator)
                .transition(.opacity.combined(with: .move(edge: .trailing)))
        case .home:
            MainTabView(coordinator: coordinator)
                .transition(.opacity.combined(with: .move(edge: .trailing)))
        }
    }
}

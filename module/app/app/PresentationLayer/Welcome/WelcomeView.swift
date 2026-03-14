//
//  WelcomeView.swift
//  app
//

import AuthenticationServices
import SwiftUI

struct WelcomeView: View {
    @State private var model: WelcomeViewModel

    @State private var showLogo = false
    @State private var showHeadline = false
    @State private var showButton = false
    @State private var showFooter = false
    @State private var backgroundScale: CGFloat = 1.1

    init(coordinator: AppCoordinator) {
        let vm = WelcomeViewModel()
        vm.coordinator = coordinator
        _model = State(wrappedValue: vm)
    }

    var body: some View {
        GeometryReader { geo in
            ZStack {
                Color.black.ignoresSafeArea()

                Image("welcomeBackground")
                    .resizable()
                    .scaledToFill()
                    .frame(width: geo.size.width, height: geo.size.height)
                    .scaleEffect(backgroundScale)
                    .clipped()
                    .ignoresSafeArea()

                LinearGradient(
                    stops: [
                        .init(color: .black.opacity(0.6), location: 0.0),
                        .init(color: .clear, location: 0.4),
                        .init(color: .black.opacity(0.7), location: 1.0)
                    ],
                    startPoint: .top,
                    endPoint: .bottom
                )
                .ignoresSafeArea()

                VStack(alignment: .leading, spacing: 0) {
                    logoRow
                    Spacer()
                    headline
                    Spacer().frame(height: 40)
                    loginButton
                    oauthDivider
                    oauthButtons
                    footer
                }
                .padding(.horizontal, 24)
                .frame(width: geo.size.width, height: geo.size.height)
            }
        }
        .onAppear {
            withAnimation(.easeOut(duration: 6)) {
                backgroundScale = 1.0
            }
            withAnimation(.easeOut(duration: 0.7).delay(0.2)) {
                showLogo = true
            }
            withAnimation(.easeOut(duration: 0.8).delay(0.5)) {
                showHeadline = true
            }
            withAnimation(.easeOut(duration: 0.7).delay(0.9)) {
                showButton = true
            }
            withAnimation(.easeOut(duration: 0.6).delay(1.1)) {
                showFooter = true
            }
        }
    }

    // MARK: - Subviews

    private var logoRow: some View {
        HStack(spacing: 8) {
            Image(systemName: "antenna.radiowaves.left.and.right")
                .foregroundStyle(Color.green)
                .font(.system(size: 20, weight: .semibold))
            Text("Logo")
                .font(.system(size: 18, weight: .semibold))
                .foregroundStyle(Color.white)
        }
        .padding(.top, 16)
        .offset(y: showLogo ? 0 : -20)
        .opacity(showLogo ? 1 : 0)
    }

    private var headline: some View {
        Text("Your private\nworkspace,\nalways with you.")
            .font(.system(size: 38, weight: .bold))
            .foregroundStyle(Color.white)
            .multilineTextAlignment(.leading)
            .lineSpacing(4)
            .offset(x: showHeadline ? 0 : -30)
            .opacity(showHeadline ? 1 : 0)
    }

    private var loginButton: some View {
        Button {
            model.onLoginTap()
        } label: {
            Text("LOGIN")
                .font(.system(size: 17, weight: .semibold))
                .foregroundStyle(Color.white)
                .frame(maxWidth: .infinity)
                .frame(height: 56)
                .background(.ultraThinMaterial)
                .clipShape(.rect(cornerRadius: 30))
        }
        .offset(y: showButton ? 0 : 30)
        .opacity(showButton ? 1 : 0)
    }

    private var oauthDivider: some View {
        HStack(spacing: 12) {
            Rectangle()
                .frame(height: 0.5)
                .foregroundStyle(Color.white.opacity(0.2))
            Text("or")
                .font(.system(size: 14))
                .foregroundStyle(Color.white.opacity(0.5))
            Rectangle()
                .frame(height: 0.5)
                .foregroundStyle(Color.white.opacity(0.2))
        }
        .padding(.top, 16)
        .offset(y: showButton ? 0 : 30)
        .opacity(showButton ? 1 : 0)
    }

    private var oauthButtons: some View {
        VStack(spacing: 12) {
            SignInWithAppleButton(.signIn) { request in
                request.requestedScopes = [.email, .fullName]
            } onCompletion: { _ in
                model.onAppleSignInTap()
            }
            .signInWithAppleButtonStyle(.white)
            .frame(height: 50)
            .clipShape(.rect(cornerRadius: 25))

            Button {
                model.onGoogleSignInTap()
            } label: {
                HStack(spacing: 8) {
                    Image(systemName: "globe")
                        .font(.system(size: 18))
                    Text("Sign in with Google")
                        .font(.system(size: 16, weight: .medium))
                }
                .foregroundStyle(Color.white)
                .frame(maxWidth: .infinity)
                .frame(height: 50)
                .background(Color.white.opacity(0.12))
                .clipShape(.rect(cornerRadius: 25))
            }
        }
        .padding(.top, 12)
        .offset(y: showButton ? 0 : 30)
        .opacity(showButton ? 1 : 0)
    }

    private var footer: some View {
        HStack(spacing: 4) {
            Text("New to app?")
                .foregroundStyle(Color.white.opacity(0.7))
            Button {
                model.onCreateAccountTap()
            } label: {
                Text("Create account")
                    .fontWeight(.semibold)
                    .foregroundStyle(Color.white)
            }
        }
        .font(.system(size: 15))
        .frame(maxWidth: .infinity)
        .padding(.top, 16)
        .padding(.bottom, 8)
        .opacity(showFooter ? 1 : 0)
    }
}

#Preview {
    WelcomeView(coordinator: AppCoordinator())
}

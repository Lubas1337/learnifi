//
//  ForgotPasswordView.swift
//  app
//

import SwiftUI

struct ForgotPasswordView: View {
    @State private var model: ForgotPasswordViewModel

    init(coordinator: AppCoordinator) {
        let vm = ForgotPasswordViewModel()
        vm.coordinator = coordinator
        _model = State(wrappedValue: vm)
    }

    var body: some View {
        ZStack {
            Color.black.ignoresSafeArea()

            ScrollView {
                VStack(spacing: 24) {
                    if model.isSuccess {
                        successContent
                    } else {
                        formContent
                    }
                }
                .padding(.horizontal, 24)
                .padding(.top, 60)
            }
        }
        .overlay(alignment: .topLeading) {
            backButton
        }
    }

    // MARK: - Form

    private var formContent: some View {
        VStack(spacing: 24) {
            header
            emailField
            errorView
            submitButton
        }
    }

    private var header: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Reset password")
                .font(.system(size: 32, weight: .bold))
                .foregroundStyle(Color.white)
            Text("Enter your email to receive a reset link")
                .font(.system(size: 16))
                .foregroundStyle(Color.white.opacity(0.6))
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private var emailField: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Email")
                .font(.system(size: 14, weight: .medium))
                .foregroundStyle(Color.white.opacity(0.7))
            TextField("", text: $model.email, prompt: Text("your@email.com").foregroundStyle(Color.white.opacity(0.3)))
                .textContentType(.emailAddress)
                .keyboardType(.emailAddress)
                .autocorrectionDisabled()
                .textInputAutocapitalization(.never)
                .font(.system(size: 16))
                .foregroundStyle(Color.white)
                .padding(16)
                .background(Color.white.opacity(0.08))
                .clipShape(.rect(cornerRadius: 12))
        }
    }

    @ViewBuilder
    private var errorView: some View {
        if let error = model.errorMessage {
            Text(error)
                .font(.system(size: 14))
                .foregroundStyle(Color.red)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
    }

    private var submitButton: some View {
        Button {
            Task { await model.onSubmitTap() }
        } label: {
            Group {
                if model.isLoading {
                    ProgressView()
                        .tint(.white)
                } else {
                    Text("Send Reset Link")
                        .font(.system(size: 17, weight: .semibold))
                }
            }
            .foregroundStyle(Color.white)
            .frame(maxWidth: .infinity)
            .frame(height: 56)
            .background(model.isFormValid ? Color.blue : Color.blue.opacity(0.4))
            .clipShape(.rect(cornerRadius: 30))
        }
        .disabled(!model.isFormValid || model.isLoading)
    }

    // MARK: - Success

    private var successContent: some View {
        VStack(spacing: 24) {
            Image(systemName: "envelope.badge.shield.half.filled")
                .font(.system(size: 56, weight: .light))
                .foregroundStyle(Color.green)

            Text("Check your email")
                .font(.system(size: 24, weight: .bold))
                .foregroundStyle(Color.white)

            Text("If an account exists with that email, you'll receive a password reset link.")
                .font(.system(size: 16))
                .foregroundStyle(Color.white.opacity(0.6))
                .multilineTextAlignment(.center)

            Button {
                model.onBackToLoginTap()
            } label: {
                Text("Back to Sign In")
                    .font(.system(size: 17, weight: .semibold))
                    .foregroundStyle(Color.white)
                    .frame(maxWidth: .infinity)
                    .frame(height: 56)
                    .background(Color.blue)
                    .clipShape(.rect(cornerRadius: 30))
            }
        }
        .padding(.top, 40)
    }

    private var backButton: some View {
        Button {
            model.onBackTap()
        } label: {
            Image(systemName: "chevron.left")
                .font(.system(size: 18, weight: .semibold))
                .foregroundStyle(Color.white)
                .frame(width: 44, height: 44)
        }
        .padding(.leading, 12)
        .padding(.top, 8)
    }
}

#Preview {
    ForgotPasswordView(coordinator: AppCoordinator())
}

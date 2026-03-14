//
//  LoginView.swift
//  app
//

import SwiftUI

struct LoginView: View {
    @State private var model: LoginViewModel

    @FocusState private var focusedField: Field?

    init(coordinator: AppCoordinator) {
        let vm = LoginViewModel()
        vm.coordinator = coordinator
        _model = State(wrappedValue: vm)
    }

    var body: some View {
        ZStack {
            Color.black.ignoresSafeArea()

            ScrollView {
                VStack(spacing: 24) {
                    header
                    emailField
                    passwordField
                    errorView
                    loginButton
                    forgotPasswordLink
                }
                .padding(.horizontal, 24)
                .padding(.top, 60)
            }
        }
        .overlay(alignment: .topLeading) {
            backButton
        }
    }

    // MARK: - Subviews

    private var header: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Welcome back")
                .font(.system(size: 32, weight: .bold))
                .foregroundStyle(Color.white)
            Text("Sign in to your account")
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
                .focused($focusedField, equals: .email)
                .submitLabel(.next)
                .onSubmit { focusedField = .password }
                .font(.system(size: 16))
                .foregroundStyle(Color.white)
                .padding(16)
                .background(Color.white.opacity(0.08))
                .clipShape(.rect(cornerRadius: 12))
        }
    }

    private var passwordField: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Password")
                .font(.system(size: 14, weight: .medium))
                .foregroundStyle(Color.white.opacity(0.7))
            SecureField("", text: $model.password, prompt: Text("Enter password").foregroundStyle(Color.white.opacity(0.3)))
                .textContentType(.password)
                .focused($focusedField, equals: .password)
                .submitLabel(.go)
                .onSubmit { Task { await model.onLoginTap() } }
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

    private var loginButton: some View {
        Button {
            Task { await model.onLoginTap() }
        } label: {
            Group {
                if model.isLoading {
                    ProgressView()
                        .tint(.white)
                } else {
                    Text("Sign In")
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

    private var forgotPasswordLink: some View {
        Button {
            model.onForgotPasswordTap()
        } label: {
            Text("Forgot password?")
                .font(.system(size: 15))
                .foregroundStyle(Color.white.opacity(0.7))
        }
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

// MARK: - Field

private extension LoginView {
    enum Field {
        case email
        case password
    }
}

#Preview {
    LoginView(coordinator: AppCoordinator())
}

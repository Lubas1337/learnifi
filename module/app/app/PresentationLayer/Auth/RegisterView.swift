//
//  RegisterView.swift
//  app
//

import SwiftUI

struct RegisterView: View {
    @State private var model: RegisterViewModel

    @FocusState private var focusedField: Field?

    init(coordinator: AppCoordinator) {
        let vm = RegisterViewModel()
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
                    confirmPasswordField
                    errorView
                    registerButton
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
            Text("Create account")
                .font(.system(size: 32, weight: .bold))
                .foregroundStyle(Color.white)
            Text("Start your journey")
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
            SecureField("", text: $model.password, prompt: Text("At least 8 characters").foregroundStyle(Color.white.opacity(0.3)))
                .textContentType(.newPassword)
                .focused($focusedField, equals: .password)
                .submitLabel(.next)
                .onSubmit { focusedField = .confirmPassword }
                .font(.system(size: 16))
                .foregroundStyle(Color.white)
                .padding(16)
                .background(Color.white.opacity(0.08))
                .clipShape(.rect(cornerRadius: 12))
            if let error = model.passwordError {
                Text(error)
                    .font(.system(size: 13))
                    .foregroundStyle(Color.orange)
            }
        }
    }

    private var confirmPasswordField: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Confirm password")
                .font(.system(size: 14, weight: .medium))
                .foregroundStyle(Color.white.opacity(0.7))
            SecureField("", text: $model.confirmPassword, prompt: Text("Repeat password").foregroundStyle(Color.white.opacity(0.3)))
                .textContentType(.newPassword)
                .focused($focusedField, equals: .confirmPassword)
                .submitLabel(.go)
                .onSubmit { Task { await model.onRegisterTap() } }
                .font(.system(size: 16))
                .foregroundStyle(Color.white)
                .padding(16)
                .background(Color.white.opacity(0.08))
                .clipShape(.rect(cornerRadius: 12))
            if let error = model.confirmPasswordError {
                Text(error)
                    .font(.system(size: 13))
                    .foregroundStyle(Color.orange)
            }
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

    private var registerButton: some View {
        Button {
            Task { await model.onRegisterTap() }
        } label: {
            Group {
                if model.isLoading {
                    ProgressView()
                        .tint(.white)
                } else {
                    Text("Create Account")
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

private extension RegisterView {
    enum Field {
        case email
        case password
        case confirmPassword
    }
}

#Preview {
    RegisterView(coordinator: AppCoordinator())
}

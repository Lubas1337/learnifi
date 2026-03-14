//
//  ResetPasswordView.swift
//  app
//

import SwiftUI

struct ResetPasswordView: View {
    @State private var model: ResetPasswordViewModel

    @FocusState private var focusedField: Field?

    init(coordinator: AppCoordinator) {
        let vm = ResetPasswordViewModel()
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
            tokenField
            newPasswordField
            confirmPasswordField
            errorView
            submitButton
        }
    }

    private var header: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("New password")
                .font(.system(size: 32, weight: .bold))
                .foregroundStyle(Color.white)
            Text("Enter the reset code from your email")
                .font(.system(size: 16))
                .foregroundStyle(Color.white.opacity(0.6))
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private var tokenField: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Reset code")
                .font(.system(size: 14, weight: .medium))
                .foregroundStyle(Color.white.opacity(0.7))
            TextField("", text: $model.token, prompt: Text("Paste code from email").foregroundStyle(Color.white.opacity(0.3)))
                .autocorrectionDisabled()
                .textInputAutocapitalization(.never)
                .focused($focusedField, equals: .token)
                .submitLabel(.next)
                .onSubmit { focusedField = .newPassword }
                .font(.system(size: 16))
                .foregroundStyle(Color.white)
                .padding(16)
                .background(Color.white.opacity(0.08))
                .clipShape(.rect(cornerRadius: 12))
        }
    }

    private var newPasswordField: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("New password")
                .font(.system(size: 14, weight: .medium))
                .foregroundStyle(Color.white.opacity(0.7))
            SecureField("", text: $model.newPassword, prompt: Text("At least 8 characters").foregroundStyle(Color.white.opacity(0.3)))
                .textContentType(.newPassword)
                .focused($focusedField, equals: .newPassword)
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
                .onSubmit { Task { await model.onSubmitTap() } }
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

    private var submitButton: some View {
        Button {
            Task { await model.onSubmitTap() }
        } label: {
            Group {
                if model.isLoading {
                    ProgressView()
                        .tint(.white)
                } else {
                    Text("Reset Password")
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
            Image(systemName: "checkmark.circle")
                .font(.system(size: 56, weight: .light))
                .foregroundStyle(Color.green)

            Text("Password reset!")
                .font(.system(size: 24, weight: .bold))
                .foregroundStyle(Color.white)

            Text("You can now sign in with your new password.")
                .font(.system(size: 16))
                .foregroundStyle(Color.white.opacity(0.6))
                .multilineTextAlignment(.center)

            Button {
                model.onBackToLoginTap()
            } label: {
                Text("Sign In")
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

// MARK: - Field

private extension ResetPasswordView {
    enum Field {
        case token
        case newPassword
        case confirmPassword
    }
}

#Preview {
    ResetPasswordView(coordinator: AppCoordinator())
}

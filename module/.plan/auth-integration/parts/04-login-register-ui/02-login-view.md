# Task 02: LoginView & LoginViewModel

## Description

Создать экран логина с email/password, error display, loading state.

## Acceptance Criteria

- Email и password text fields
- Login button (disabled при пустых полях или loading)
- Error message display
- Loading indicator
- "Forgot password?" link (навигация к ForgotPasswordView — part 05)
- LoginViewModel: валидация, вызов AuthService.login(), навигация через coordinator
- @Observable паттерн, @MainActor

## Files
- `app/app/PresentationLayer/Auth/LoginView.swift`
- `app/app/PresentationLayer/Auth/LoginViewModel.swift`

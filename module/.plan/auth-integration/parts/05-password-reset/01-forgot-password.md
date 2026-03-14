# Task 01: ForgotPasswordView & ViewModel

## Description

Экран запроса сброса пароля: email field, submit, success message.

## Acceptance Criteria

- Email field + Submit button
- Loading state
- Success message: "If an account exists, a reset email has been sent"
- ForgotPasswordViewModel: вызов AuthService.forgotPassword()
- Кнопка "Back to Login" после успеха
- @Observable паттерн

## Files
- `app/app/PresentationLayer/Auth/ForgotPasswordView.swift`
- `app/app/PresentationLayer/Auth/ForgotPasswordViewModel.swift`

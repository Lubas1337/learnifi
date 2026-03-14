# Task 02: ResetPasswordView & ViewModel

## Description

Экран ввода нового пароля после получения reset token.

## Acceptance Criteria

- Token field (или pre-filled из deep link)
- New password + confirm password fields
- Валидация: 8-72 chars, passwords match
- Submit button, loading state, error display
- Success → навигация к LoginView
- ResetPasswordViewModel: вызов AuthService.resetPassword()
- Route в AppCoordinator

## Files
- `app/app/PresentationLayer/Auth/ResetPasswordView.swift`
- `app/app/PresentationLayer/Auth/ResetPasswordViewModel.swift`
- `app/app/ApplicationLayer/AppCoordinator.swift` (modify)
- `app/app/ApplicationLayer/AppRootView.swift` (modify)

# Part 05 — Password Reset Flow

**Status**: blocked
**Size**: M
**Dependencies**: 03
**Agent**: auto
**Skill hint**: ios-dev-guidelines, swiftui-patterns-developer

## Goal

Создать экраны Forgot Password и Reset Password. Навигация из LoginView.

## Files Affected

- `app/app/PresentationLayer/Auth/ForgotPasswordView.swift` (new)
- `app/app/PresentationLayer/Auth/ForgotPasswordViewModel.swift` (new)
- `app/app/PresentationLayer/Auth/ResetPasswordView.swift` (new)
- `app/app/PresentationLayer/Auth/ResetPasswordViewModel.swift` (new)
- `app/app/ApplicationLayer/AppCoordinator.swift` (modify — routes)
- `app/app/ApplicationLayer/AppRootView.swift` (modify — cases)

## Notes

- ForgotPassword: email → submit → success message (бэкенд всегда 200)
- ResetPassword: token (из email deep link) + new password → submit
- Deep link handling для reset-password token можно добавить позже

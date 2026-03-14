# Part 06 — OAuth (Apple + Google)

**Status**: blocked
**Size**: L
**Dependencies**: 03
**Agent**: auto
**Skill hint**: ios-dev-guidelines

## Goal

Реализовать Sign in with Apple (нативный) и Sign in with Google (ASWebAuthenticationSession). Добавить кнопки в WelcomeView/LoginView.

## Files Affected

- `app/app/ServiceLayer/Auth/OAuthService.swift` (new)
- `app/app/PresentationLayer/Welcome/WelcomeView.swift` (modify — OAuth buttons)
- `app/app/PresentationLayer/Auth/LoginView.swift` (modify — OAuth buttons)

## Notes

- Apple: ASAuthorizationAppleIDProvider → identity token → POST `/auth/apple/callback` (может потребовать адаптации бэкенда для принятия identity token вместо code)
- Google: ASWebAuthenticationSession → redirect `/auth/google` → callback с tokens
- Кнопки OAuth на WelcomeView и LoginView
- SignInWithAppleButton из AuthenticationServices framework

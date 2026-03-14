# Task 01: Sign in with Apple

## Description

Нативный Apple Sign In через ASAuthorizationAppleIDProvider.

## Acceptance Criteria

- OAuthService.signInWithApple() — запускает ASAuthorizationAppleIDProvider flow
- Получает identity token → отправляет на backend
- Сохраняет tokens через AuthService
- Обработка ошибок (user cancelled, failed)

## Files
- `app/app/ServiceLayer/Auth/OAuthService.swift`

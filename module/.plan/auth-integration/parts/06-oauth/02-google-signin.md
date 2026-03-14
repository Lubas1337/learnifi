# Task 02: Sign in with Google

## Description

Google Sign In через ASWebAuthenticationSession redirect flow.

## Acceptance Criteria

- OAuthService.signInWithGoogle() — запускает ASWebAuthenticationSession
- URL: `{baseURL}/auth/google` → redirect → callback с tokens
- Парсинг callback URL для извлечения tokens
- Сохраняет tokens через KeychainService
- Custom URL scheme или universal link для callback

## Files
- `app/app/ServiceLayer/Auth/OAuthService.swift` (extend)

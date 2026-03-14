# Task 03: AuthService Implementation

## Description

Реализовать AuthServiceProtocol. Использует APIClient + KeychainService. Сохраняет токены после login/register/refresh. Auto-refresh при 401.

## Acceptance Criteria

- login/register: вызывает API → сохраняет токены в Keychain → возвращает user (через /auth/me)
- refresh: вызывает /auth/refresh → обновляет токены в Keychain
- logout: вызывает /auth/logout → очищает Keychain
- Token refresh lock — Actor или serial queue для предотвращения concurrent refreshes
- Обработка 401 в APIClient: попытка refresh → retry original request

## Files
- `app/app/ServiceLayer/Auth/AuthService.swift`

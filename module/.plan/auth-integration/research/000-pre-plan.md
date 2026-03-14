# Pre-Plan Research: auth-integration

## Date: 2026-03-13

## Codebase Analysis

### Current State
- 10 Swift files total, skeleton app
- `UserSessionService` — заглушка: `isLoggedIn` bool в UserDefaults
- `HealthCheckService` — единственный реальный API-вызов (GET `/health/live`)
- Нет Networking Layer, нет DI (Factory не подключён), нет Keychain
- `AppCoordinator` — маршрутизация: splash → health check → welcome/home
- `WelcomeView` — LOGIN просто ставит `isLoggedIn = true`, Create Account — TODO

### Backend API (полностью реализован)
- Envelope формат: `{ success: bool, data: T?, error: string? }`
- `TokenPair`: `{ access_token, refresh_token, expires_in }`
- `User`: `{ id, email, role, email_verified, provider, created_at, updated_at }`
- Password: min 8, max 72 символов
- Refresh token формат: `<session_id>.<token>` (rotation с reuse detection)
- OAuth: Apple + Google через redirect flow
- ForgotPassword: всегда 200 (не раскрывает существование аккаунта)

### Existing Patterns
- `@Observable` macro (не ObservableObject)
- Coordinator pattern: `AppCoordinator.Route` enum + switch в `AppRootView`
- Нет Factory DI — singleton `UserSessionService.shared`, прямое создание `HealthCheckService()`
- `APIConfig.baseURL` — единая точка конфигурации base URL
- `APIResponse<T>` приватно внутри HealthCheckService — нужно вынести

### API_GUIDE.md Conventions
- Все ответы через `APIResponse<T>` envelope
- Base URL только из `APIConfig`
- Timeout всегда задавать (по умолчанию 10с)
- Один сервис — один файл
- DTO рядом с сервисом

## Key Decisions

1. **Без Factory DI** — следуем текущему паттерну проекта
2. **Security framework** для Keychain напрямую
3. **APIClient** — generic с auto-refresh interceptor
4. **Apple Sign-In** — нативный flow (ASAuthorizationAppleIDProvider)
5. **Google Sign-In** — ASWebAuthenticationSession redirect

## Risks

- OAuth Apple: бэкенд `/auth/apple/callback` ожидает code + state из redirect. Для iOS нативного flow нужен POST с identity token → может потребовать доработки бэкенда
- Token refresh race condition: concurrent requests при истёкшем access token → нужен lock/serial queue для refresh

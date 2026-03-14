# auth-integration — Интеграция системы авторизации

## Vision

Интегрировать полную систему авторизации с бэкенда в iOS приложение, заменив заглушки реальными API-вызовами с безопасным хранением токенов в Keychain и автоматическим управлением сессиями.

## Goals

1. Безопасное хранение токенов (Keychain вместо UserDefaults)
2. Generic Networking Layer с auto-refresh и Bearer interceptor
3. Полный auth flow: Login, Registration, Logout
4. Password Recovery: Forgot/Reset Password
5. OAuth: Sign in with Apple (native) + Google (ASWebAuthenticationSession)
6. Автоматическое управление сессией (transparent token refresh, обработка 401)

## Backend API Reference

### Endpoints
| Method | Path | Auth | Request | Response |
|--------|------|------|---------|----------|
| POST | `/auth/register` | No | `{email, password}` | `{access_token, refresh_token, expires_in}` |
| POST | `/auth/login` | No | `{email, password}` | `{access_token, refresh_token, expires_in}` |
| POST | `/auth/refresh` | No | `{refresh_token}` | `{access_token, refresh_token, expires_in}` |
| GET | `/auth/me` | Bearer | — | `{id, email, role, email_verified, provider, created_at, updated_at}` |
| POST | `/auth/logout` | Bearer | — | `{message}` |
| POST | `/auth/forgot-password` | No | `{email}` | `{message}` |
| POST | `/auth/reset-password` | No | `{token, new_password}` | `{message}` |
| GET | `/auth/{provider}` | No | — | 307 redirect |
| GET | `/auth/{provider}/callback` | No | `?code=&state=` | `{access_token, refresh_token, expires_in}` |

### Response Envelope
```json
{ "success": true, "data": { ... } }
{ "success": false, "error": "message" }
```

### Tokens
- Access Token: JWT HS256, 15min TTL
- Refresh Token: opaque `<session_id>.<token>`, 14 days TTL, rotation with reuse detection

## Parts

| # | Part | Size | Dependencies | Status | Agent | Parallel |
|---|------|------|--------------|--------|-------|----------|
| 01 | [Networking Layer](parts/01-networking-layer/META.md) | M | — | ready | auto | ✅ with 02 |
| 02 | [Keychain Storage](parts/02-keychain-storage/META.md) | S | — | ready | none | ✅ with 01 |
| 03 | [Auth Service](parts/03-auth-service/META.md) | M | 01, 02 | blocked | auto | ❌ |
| 04 | [Login & Register UI](parts/04-login-register-ui/META.md) | L | 03 | blocked | auto | ✅ with 05, 06 |
| 05 | [Password Reset](parts/05-password-reset/META.md) | M | 03 | blocked | auto | ✅ with 04, 06 |
| 06 | [OAuth](parts/06-oauth/META.md) | L | 03 | blocked | auto | ✅ with 04, 05 |
| 07 | [Session Management](parts/07-session-management/META.md) | M | 03, 04 | blocked | auto | ❌ |

## Architecture Decisions

- **Без Factory DI** — используем прямое создание сервисов (текущий паттерн проекта). Factory подключается отдельной задачей позже.
- **Security framework** для Keychain — без сторонних библиотек.
- **APIResponse<T>** — вынести из HealthCheckService в отдельный файл (согласно API_GUIDE.md).
- **Apple Sign-In** — нативный ASAuthorizationAppleIDProvider → identity token → backend.
- **Google Sign-In** — ASWebAuthenticationSession → redirect flow через backend.

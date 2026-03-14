# Part 03: Auth Endpoints

- **Status**: done
- **Dependencies**: 01-foundation, 02-token-service
- **Parallel**: with 04-auth-middleware
- **Delegatable**: yes
- **Size**: M
- **Branch**: feat/auth-endpoints

## Goal
Реализовать HTTP endpoints для регистрации, входа, выхода и обновления токенов.

## Files Affected
- internal/application/commands/register_user.go
- internal/application/commands/login_user.go
- internal/application/commands/refresh_token.go
- internal/application/commands/logout_user.go
- internal/infrastructure/http/handlers/auth_handler.go
- internal/infrastructure/http/routes.go

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | Register command + handler | done |
| 02 | Login command + handler | done |
| 03 | Refresh token command + handler | done |
| 04 | Logout command + handler | done |
| 05 | HTTP auth handler (POST /auth/*) | done |

## Notes
- POST /auth/register — email, password → user + token pair
- POST /auth/login — email, password → token pair
- POST /auth/refresh — refresh_token → new token pair
- POST /auth/logout — revoke refresh token
- Validation: go-playground/validator/v10
- Response format: unified envelope {data, error}

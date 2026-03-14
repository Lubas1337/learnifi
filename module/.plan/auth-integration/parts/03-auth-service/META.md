# Part 03 — Auth Models & Service

**Status**: blocked
**Size**: M
**Dependencies**: 01, 02
**Agent**: auto
**Skill hint**: ios-dev-guidelines

## Goal

Создать DTO модели для auth endpoints, протокол и реализацию AuthService. Сервис использует APIClient для запросов и KeychainService для сохранения токенов. Включает auto-refresh логику.

## Files Affected

- `app/app/ServiceLayer/Auth/AuthModels.swift` (new)
- `app/app/ServiceLayer/Auth/AuthServiceProtocol.swift` (new)
- `app/app/ServiceLayer/Auth/AuthService.swift` (new)

## Notes

- DTO: LoginRequest, RegisterRequest, RefreshRequest, ForgotPasswordRequest, ResetPasswordRequest
- Response: TokenPairResponse, UserResponse, MessageResponse
- AuthService сохраняет токены в Keychain после login/register/refresh
- Auto-refresh: при получении 401 — попытка refresh → если успешно, повторить оригинальный запрос
- Token refresh lock — предотвращение concurrent refresh requests

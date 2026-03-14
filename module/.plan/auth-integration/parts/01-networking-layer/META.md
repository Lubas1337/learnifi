# Part 01 — Networking Layer (APIClient)

**Status**: ready
**Size**: M
**Dependencies**: —
**Agent**: auto
**Skill hint**: ios-dev-guidelines

## Goal

Создать generic networking layer: APIClient, APIError, APIEndpoint, вынести APIResponse из HealthCheckService. Bearer token interceptor для автоматического добавления Authorization header.

## Files Affected

- `app/app/ServiceLayer/Networking/APIClient.swift` (new)
- `app/app/ServiceLayer/Networking/APIEndpoint.swift` (new)
- `app/app/ServiceLayer/Networking/APIError.swift` (new)
- `app/app/ServiceLayer/APIResponse.swift` (new — вынос из HealthCheckService)
- `app/app/ServiceLayer/HealthCheckService.swift` (modify — использовать APIResponse из нового файла)

## Notes

- Следовать конвенциям из `app/app/ServiceLayer/API_GUIDE.md`
- `APIResponse<T>` — envelope `{ success, data, error }`
- JSON encoder/decoder: snakeCase strategy
- Bearer token: читать accessToken из KeychainService (part 02), но не блокировать — если нет токена, отправлять без header
- Auto-refresh: НЕ в этой части (будет в part 03, AuthService)

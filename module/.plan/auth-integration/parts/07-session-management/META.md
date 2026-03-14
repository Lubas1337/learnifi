# Part 07 — Session Management & Routing

**Status**: blocked
**Size**: M
**Dependencies**: 03, 04
**Agent**: auto
**Skill hint**: ios-dev-guidelines

## Goal

Обновить AppCoordinator для проверки токенов из Keychain вместо UserDefaults. Auto-refresh при старте. Обработка 401. Удалить UserSessionService.

## Files Affected

- `app/app/ApplicationLayer/AppCoordinator.swift` (modify)
- `app/app/ServiceLayer/UserSessionService.swift` (delete)

## Notes

- `performHealthCheck()`: health check → если есть refresh token → попытка refresh → если OK → home, если 401 → welcome
- Глобальная обработка 401 в APIClient → trigger logout flow
- `logout()`: вызов AuthService.logout() + clear Keychain → welcome route
- После удаления UserSessionService — проверить что нет оставшихся ссылок (`rg "UserSessionService"`)

# Part 02 — Keychain Token Storage

**Status**: ready
**Size**: S
**Dependencies**: —
**Agent**: none
**Skill hint**: ios-dev-guidelines

## Goal

Создать KeychainService для безопасного хранения access/refresh токенов через Security framework.

## Files Affected

- `app/app/ServiceLayer/KeychainService.swift` (new)

## Notes

- Использовать Security framework напрямую (SecItemAdd, SecItemCopyMatching, SecItemUpdate, SecItemDelete)
- Convenience properties: `accessToken`, `refreshToken`
- `clearAll()` для logout
- `var isLoggedIn: Bool` — проверка наличия accessToken
- Service identifier: bundle ID приложения

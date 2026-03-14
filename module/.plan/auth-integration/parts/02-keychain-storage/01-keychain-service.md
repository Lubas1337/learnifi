# Task 01: KeychainService

## Description

Реализовать KeychainService с CRUD операциями для строковых значений через Security framework.

## Acceptance Criteria

- `save(_ value: String, for key: String) throws`
- `load(for key: String) -> String?`
- `delete(for key: String)`
- `accessToken: String?` (get/set convenience)
- `refreshToken: String?` (get/set convenience)
- `clearAll()` — удаляет все auth токены
- `isLoggedIn: Bool` — наличие accessToken

## Files
- `app/app/ServiceLayer/KeychainService.swift`

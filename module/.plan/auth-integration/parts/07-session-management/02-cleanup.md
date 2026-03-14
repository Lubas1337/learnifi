# Task 02: Remove UserSessionService

## Description

Удалить UserSessionService.swift. Проверить и убрать все оставшиеся ссылки.

## Acceptance Criteria

- `UserSessionService.swift` удалён
- `rg "UserSessionService" --type swift` возвращает 0 результатов
- Все ранее зависимые от него файлы используют KeychainService

## Files
- `app/app/ServiceLayer/UserSessionService.swift` (delete)

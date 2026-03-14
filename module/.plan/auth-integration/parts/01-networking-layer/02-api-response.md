# Task 02: APIResponse extraction

## Description

Вынести `APIResponse<T>` из приватного определения в HealthCheckService в отдельный файл. Обновить HealthCheckService.

## Acceptance Criteria

- `APIResponse<T: Decodable>` с полями `success: Bool`, `data: T?`, `error: String?`
- HealthCheckService использует новый общий `APIResponse` вместо приватного
- Компилируется без ошибок

## Files
- `app/app/ServiceLayer/APIResponse.swift` (new)
- `app/app/ServiceLayer/HealthCheckService.swift` (modify)

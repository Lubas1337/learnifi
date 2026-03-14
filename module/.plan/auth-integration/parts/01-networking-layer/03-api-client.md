# Task 03: APIClient

## Description

Создать generic APIClient с методом `request<T: Decodable>(_ endpoint: APIEndpoint) async throws -> T`. Обрабатывает envelope, Bearer token injection, JSON coding.

## Acceptance Criteria

- Generic `request<T>` метод, возвращает `T` (уже unwrapped из envelope)
- Автоматический Bearer token из KeychainService (если доступен)
- JSON encoder: `.convertToSnakeCase`
- JSON decoder: `.convertFromSnakeCase`
- Корректная обработка ошибок через APIError
- Timeout по умолчанию 10 секунд

## Files
- `app/app/ServiceLayer/Networking/APIClient.swift` (new)

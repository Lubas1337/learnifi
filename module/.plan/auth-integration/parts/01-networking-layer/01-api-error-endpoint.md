# Task 01: APIError и APIEndpoint

## Description

Создать `APIError` enum и `APIEndpoint` struct для типизированного описания API-запросов.

## Acceptance Criteria

- `APIError`: network, decoding, httpError(statusCode, message), unauthorized, unknown
- `APIError` conforms to `LocalizedError` с `errorDescription`
- `APIEndpoint`: method (GET/POST/PUT/DELETE), path, headers, body (Encodable?), queryItems
- `APIEndpoint` может построить `URLRequest` из `APIConfig.baseURL`

## Files
- `app/app/ServiceLayer/Networking/APIError.swift`
- `app/app/ServiceLayer/Networking/APIEndpoint.swift`

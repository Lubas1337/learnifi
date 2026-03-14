# Task 01: Auth Models (DTO)

## Description

Создать модели запросов и ответов для auth API endpoints.

## Acceptance Criteria

- Request: `LoginRequest(email, password)`, `RegisterRequest(email, password)`, `RefreshRequest(refreshToken)`, `ForgotPasswordRequest(email)`, `ResetPasswordRequest(token, newPassword)`
- Response: `TokenPairResponse(accessToken, refreshToken, expiresIn)`, `UserResponse(id, email, role, emailVerified, provider, createdAt, updatedAt)`, `MessageResponse(message)`
- Все Codable с snakeCase mapping
- UserResponse.createdAt/updatedAt — Date (ISO8601)

## Files
- `app/app/ServiceLayer/Auth/AuthModels.swift`

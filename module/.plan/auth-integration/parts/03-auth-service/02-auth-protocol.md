# Task 02: AuthServiceProtocol

## Description

Определить протокол для auth operations.

## Acceptance Criteria

- `login(email:password:) async throws -> UserResponse`
- `register(email:password:) async throws -> UserResponse`
- `refresh() async throws`
- `logout() async throws`
- `me() async throws -> UserResponse`
- `forgotPassword(email:) async throws`
- `resetPassword(token:newPassword:) async throws`

## Files
- `app/app/ServiceLayer/Auth/AuthServiceProtocol.swift`

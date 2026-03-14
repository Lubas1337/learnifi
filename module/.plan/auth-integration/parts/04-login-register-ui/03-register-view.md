# Task 03: RegisterView & RegisterViewModel

## Description

Создать экран регистрации с email/password/confirm, валидацией, error display.

## Acceptance Criteria

- Email, password, confirm password fields
- Register button (disabled при невалидных данных или loading)
- Валидация: email формат, password 8-72 chars, passwords match
- Error message display (inline per field + general)
- Loading indicator
- RegisterViewModel: валидация, вызов AuthService.register(), навигация
- @Observable паттерн, @MainActor

## Files
- `app/app/PresentationLayer/Auth/RegisterView.swift`
- `app/app/PresentationLayer/Auth/RegisterViewModel.swift`

# Task 04: Update WelcomeView Navigation

## Description

Обновить WelcomeView и WelcomeViewModel: LOGIN → навигация к LoginView, Create account → RegisterView.

## Acceptance Criteria

- LOGIN кнопка → `coordinator.showLogin()` (вместо `UserSessionService.shared.isLoggedIn = true`)
- Create account → `coordinator.showRegister()`
- Удалить зависимость от UserSessionService в WelcomeViewModel

## Files
- `app/app/PresentationLayer/Welcome/WelcomeView.swift`
- `app/app/PresentationLayer/Welcome/WelcomeViewModel.swift`

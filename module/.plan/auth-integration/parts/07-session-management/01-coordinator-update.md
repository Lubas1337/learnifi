# Task 01: Update AppCoordinator Session Logic

## Description

Заменить UserSessionService на KeychainService в AppCoordinator. Добавить auto-refresh при старте.

## Acceptance Criteria

- `performHealthCheck()`: health → если KeychainService.isLoggedIn → попытка AuthService.refresh() → если OK → .home, если fail → .welcome
- Если нет токенов → .welcome
- `logout()`: AuthService.logout() → KeychainService.clearAll() → .welcome route

## Files
- `app/app/ApplicationLayer/AppCoordinator.swift`

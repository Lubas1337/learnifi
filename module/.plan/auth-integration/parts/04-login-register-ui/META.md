# Part 04 — Login & Register UI

**Status**: blocked
**Size**: L
**Dependencies**: 03
**Agent**: auto
**Skill hint**: ios-dev-guidelines, swiftui-patterns-developer

## Goal

Создать экраны Login и Register с валидацией, error display, loading state. Обновить WelcomeView для навигации к этим экранам. Обновить AppCoordinator с новыми routes.

## Files Affected

- `app/app/PresentationLayer/Auth/LoginView.swift` (new)
- `app/app/PresentationLayer/Auth/LoginViewModel.swift` (new)
- `app/app/PresentationLayer/Auth/RegisterView.swift` (new)
- `app/app/PresentationLayer/Auth/RegisterViewModel.swift` (new)
- `app/app/PresentationLayer/Welcome/WelcomeView.swift` (modify)
- `app/app/PresentationLayer/Welcome/WelcomeViewModel.swift` (modify)
- `app/app/ApplicationLayer/AppCoordinator.swift` (modify — добавить routes)
- `app/app/ApplicationLayer/AppRootView.swift` (modify — добавить case)

## Notes

- Следовать @Observable паттерну (не ObservableObject)
- Email валидация: формат email
- Password валидация: 8-72 символов
- Register: confirm password field (должен совпадать)
- Loading state, error display
- Навигация через AppCoordinator.Route

# Part 11: Email Migration

- **Status**: done
- **Dependencies**: 05
- **Parallel**: -
- **Delegatable**: yes
- **Size**: S
- **Agent**: none
- **Branch**: feat/notification-email-migration

## Goal
Мигрировать auth модуль с старого EmailSender порта на NotificationSender. Verification и password reset emails отправляются через notification module.

## Files Affected
- internal/application/ports/email.go (deprecate или удалить)
- internal/infrastructure/external/email_sender.go (удалить)
- internal/application/commands/verify_email.go (использовать notification)
- internal/application/commands/reset_password.go (использовать notification)
- internal/app/container.go (убрать LogEmailSender wiring)

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | Заменить EmailSender на SendNotificationHandler в auth commands | todo |
| 02 | Создать шаблоны verification и password_reset (если не в Part 02) | todo |
| 03 | Удалить старый EmailSender порт и LogEmailSender | todo |
| 04 | Обновить app container wiring | todo |
| 05 | Тесты — проверить что auth flow работает через notification | todo |

## Notes
- Verification email: template "verification", channel email, type transactional
- Password reset: template "password_reset", channel email, type transactional
- Обратная совместимость не нужна — полная замена
- Skill hint: go-senior-developer

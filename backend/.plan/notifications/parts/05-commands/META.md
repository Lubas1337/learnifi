# Part 05: Commands

- **Status**: done
- **Dependencies**: 01, 02, 04
- **Parallel**: with 08
- **Delegatable**: yes
- **Size**: L
- **Agent**: auto
- **Branch**: feat/notification-commands

## Goal
Реализовать CQRS command handlers: SendNotification, SendBatchNotification, MarkRead, UpdatePreferences. Проверка user preferences перед отправкой.

## Files Affected
- internal/notification/application/commands/send_notification.go
- internal/notification/application/commands/send_notification_test.go
- internal/notification/application/commands/send_batch.go
- internal/notification/application/commands/send_batch_test.go
- internal/notification/application/commands/mark_read.go
- internal/notification/application/commands/mark_read_test.go
- internal/notification/application/commands/update_preferences.go
- internal/notification/application/commands/update_preferences_test.go
- internal/notification/application/commands/doc.go

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | SendNotificationHandler (validate, check prefs, render template, save, publish to NATS) | todo |
| 02 | SendBatchNotificationHandler (batch processing) | todo |
| 03 | MarkReadHandler (mark notification as read) | todo |
| 04 | UpdatePreferencesHandler (upsert user preferences) | todo |
| 05 | Preference checking logic (skip if channel disabled for type) | todo |
| 06 | doc.go | todo |
| 07 | Unit тесты для каждого handler | todo |

## Notes
- SendNotification flow: validate → check preferences → render template → save to DB (pending) → publish NATS event → return
- Если preferences.Enabled == false для данного type+channel → skip с ErrChannelDisabled
- Template rendering опционально — можно отправить raw subject+body
- NATS subject: notifications.send.<channel> (e.g., notifications.send.email)
- MarkRead: обновить статус + read_at timestamp
- Skill hint: go-senior-developer, backend-patterns

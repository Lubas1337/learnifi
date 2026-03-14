# Part 06: Queries

- **Status**: done
- **Dependencies**: 04
- **Parallel**: -
- **Delegatable**: yes
- **Size**: S
- **Agent**: auto
- **Branch**: feat/notification-queries

## Goal
Реализовать CQRS query handlers: ListNotifications, GetPreferences, CountUnread.

## Files Affected
- internal/notification/application/queries/list_notifications.go
- internal/notification/application/queries/list_notifications_test.go
- internal/notification/application/queries/get_preferences.go
- internal/notification/application/queries/get_preferences_test.go
- internal/notification/application/queries/count_unread.go
- internal/notification/application/queries/count_unread_test.go
- internal/notification/application/queries/doc.go

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | ListNotificationsHandler (paginated, by user_id) | todo |
| 02 | GetPreferencesHandler (all preferences for user) | todo |
| 03 | CountUnreadHandler (count notifications with status != read) | todo |
| 04 | doc.go | todo |
| 05 | Unit тесты | todo |

## Notes
- ListNotifications: pagination (limit, offset), фильтр по channel/type/status
- CountUnread: COUNT WHERE user_id = ? AND status NOT IN ('read', 'failed')
- Все queries readonly — не модифицируют данные
- Skill hint: go-senior-developer

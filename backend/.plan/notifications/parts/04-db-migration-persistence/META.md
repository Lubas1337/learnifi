# Part 04: DB Migration + Persistence

- **Status**: done
- **Dependencies**: -
- **Parallel**: with 01, 02
- **Delegatable**: yes
- **Size**: M
- **Agent**: auto
- **Branch**: feat/notification-persistence

## Goal
Создать PostgreSQL миграции для notification таблиц и реализовать repository adapters (pgx).

## Files Affected
- migrations/00004_notifications.sql
- internal/notification/infrastructure/persistence/notification_postgres.go
- internal/notification/infrastructure/persistence/preference_postgres.go
- internal/notification/infrastructure/persistence/doc.go

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | SQL миграция: notifications table | done |
| 02 | SQL миграция: notification_preferences table | done |
| 03 | Indexes (user_id, status, created_at, type+channel) | done |
| 04 | NotificationPostgres (implements NotificationRepository) | done |
| 05 | PreferencePostgres (implements PreferenceRepository) | done |
| 06 | doc.go | done |
| 07 | Integration тесты (если Docker доступен) | skipped |

## Notes
- Goose format (-- +goose Up / -- +goose Down)
- notifications: id UUID PK, user_id FK → users, channel, type, status, subject, body, metadata JSONB, provider_ref, fail_reason, sent_at, read_at, created_at, updated_at
- notification_preferences: id UUID PK, user_id FK → users, type, channel, enabled, created_at, updated_at + UNIQUE(user_id, type, channel)
- Indexes: (user_id, created_at DESC) для листинга, (status) для worker query, (user_id, type, channel) для preferences lookup
- Паттерн: аналог persistence/user_postgres.go, session_postgres.go
- Skill hint: go-senior-developer

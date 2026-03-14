# Changelog

## Wave 4 — 2026-03-14
- **Part 10: Container Wiring** — notification.Container, app container integration, router registration, consumer start/stop

## Wave 3 — 2026-03-14
- **Part 07: NATS Worker** — JetStream stream, publisher, consumer с retry/backoff/DLQ, MODULE.md
- **Part 09: HTTP Handlers** — 6 endpoints (send, list, count unread, mark read, preferences CRUD), 17 тестов
- **Part 11: Email Migration** — NotificationEmailAdapter (bridge old EmailSender → new notification module)

## Wave 2 — 2026-03-14
- **Part 03: Resend Adapter** — ResendSender с rate limiting (2 req/s), factory registration, 4 теста
- **Part 05: Commands** — SendNotification, MarkRead, UpdatePreferences с preference check, 15 тестов
- **Part 06: Queries** — ListNotifications, GetPreferences, CountUnread, 13 тестов
- **Part 08: Webhook Handler** — Resend delivery webhooks, event parsing, status update, FindByProviderRef, 6 тестов

## Wave 1 — 2026-03-14
- **Part 01: Config + Provider Registry** — NotificationConfig, SenderRegistry, LogSender, env overrides, 5 тестов
- **Part 02: Template Engine** — HTMLRenderer, 4 email шаблона, CSS inlining, embed.FS, 16 тестов
- **Part 04: DB Migration + Persistence** — SQL миграция (notifications, notification_preferences), NotificationPostgres, PreferencePostgres

# Pre-Plan Research: Notification Module

## Date: 2026-03-13

## Кодебаза

### Существующий notification код (domain layer)
- `internal/domain/entities/notification.go` — агрегат Notification с lifecycle (pending→queued→sent→delivered/failed/read), immutable methods
- `internal/domain/entities/notification_preference.go` — настройки per user/type/channel
- `internal/domain/entities/notification_template.go` — value object шаблона (name, channel, subject, body, vars)
- `internal/domain/repositories/notification_repository.go` — интерфейс (FindByID, FindByUserID, CountByUserID, Create, Update)
- `internal/domain/repositories/preference_repository.go` — интерфейс (FindByUserID, FindByUserAndType, Upsert)
- `internal/application/ports/notification_sender.go` — порт NotificationSender (Send, Channel)
- `internal/application/ports/template_renderer.go` — порт TemplateRenderer (Render → Subject, HTML, Text)
- Domain errors: ErrChannelDisabled, ErrTemplateNotFound, ErrProviderUnavailable

### Связанный код
- `internal/application/ports/email.go` — старый EmailSender (SendVerification, SendPasswordReset)
- `internal/infrastructure/external/email_sender.go` — LogEmailSender (заглушка)
- `internal/ai/infrastructure/providers/registry.go` — паттерн Registry+Factory для провайдеров (референс)

### Зависимости (go.mod)
- go-chi, pgx/v5, go-redis/v9, nats.go, slog, OTEL — всё на месте
- Resend SDK и go-premailer НЕ добавлены

## Внешние исследования

### Resend Go SDK (`github.com/resend/resend-go/v3` v3.1.1)
- Emails: Send, SendWithContext, Get, List, Update, Cancel
- Batch: Send (до 100 emails), с IdempotencyKey
- Webhooks: Verify (Svix), event constants (EmailSent, EmailDelivered, EmailBounced, etc.)
- Templates: Create, Get, List, Update, Publish, Duplicate, Remove
- Rate limit: 2 req/s per team

### Webhook events
- email.sent, email.delivered, email.bounced, email.opened, email.clicked, email.complained, email.failed, email.delivery_delayed
- Verification: Svix headers (svix-id, svix-timestamp, svix-signature), tolerance 300s

### Альтернативные библиотеки
- nikoksr/notify (3.7k stars) — 33+ сервисов, простой fan-out, но нет workflow
- matcornic/hermes (3k stars) — генерация responsive HTML emails из Go structs
- go-premailer (194 stars) — CSS inlining для email HTML
- Boostport/mjml-go — MJML→HTML через Wasm, медленнее (35-170ms vs 2-8ms)

### Архитектурные решения
1. **Async dispatch через NATS JetStream** — publish notification event, consumer отправляет через провайдер
2. **Retry** — JetStream MaxDeliver + BackOff (1s, 5s, 30s, 2m, 10m)
3. **DLQ** — через advisory subjects $JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES
4. **Throttling** — internal rate limiter перед вызовом Resend API (2 req/s)
5. **Provider Registry** — аналог AI registry, factory pattern для email senders

## Решения

| Решение | Выбор | Альтернатива | Причина |
|---------|-------|-------------|---------|
| Email provider | Resend SDK | SendGrid, SES | Простой API, Go SDK, webhooks |
| Template rendering | html/template + go-premailer | hermes, mjml-go | Гибкость, нативный Go, быстрее |
| Async dispatch | NATS JetStream | Redis Streams, Kafka | Уже в стеке, at-least-once delivery |
| Module structure | Отдельный bounded context | Flat в infrastructure/ | Изоляция, как AI module |
| CSS inlining | go-premailer | Inline в шаблонах | Автоматизация, maintainability |

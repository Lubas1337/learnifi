# Plan: Notifications

## Vision
Полноценный notification module с multi-channel dispatch (email/push/inapp), Resend провайдером, async обработкой через NATS JetStream, webhook-интеграцией для отслеживания доставки и REST API.

## Goals
1. Provider registry + Resend adapter для отправки email нотификаций
2. Template engine с embedded HTML шаблонами и CSS inlining
3. Application layer (CQRS commands/queries) с проверкой user preferences
4. Async dispatch через NATS JetStream с retry, backoff и dead letter queue
5. REST API для управления нотификациями и пользовательскими preferences

## Parts

| # | Part | Status | Depends | Parallel | Size | Agent |
|---|------|--------|---------|----------|------|-------|
| 01 | Config + Provider Registry | done | - | with 02, 04 | M | auto |
| 02 | Template Engine | done | - | with 01, 04 | M | auto |
| 03 | Resend Adapter | done | 01 | - | M | auto |
| 04 | DB Migration + Persistence | done | - | with 01, 02 | M | auto |
| 05 | Commands | done | 01, 02, 04 | with 08 | L | auto |
| 06 | Queries | done | 04 | - | S | auto |
| 07 | NATS Worker | done | 03, 05 | with 09 | L | auto |
| 08 | Webhook Handler | done | 04 | with 05 | M | auto |
| 09 | HTTP Handlers | done | 05, 06 | with 07 | M | auto |
| 10 | Container Wiring | done | 03, 07, 08, 09 | - | M | auto |
| 11 | Email Migration | done | 05 | - | S | none |

## Research
- [000-pre-plan.md](research/000-pre-plan.md) — Pre-plan research: Resend SDK, Go notification patterns, архитектура

## Constraints
- Domain NEVER импортирует infrastructure (hexagonal architecture)
- Notification module как отдельный bounded context (internal/notification/)
- Reuse domain entities из internal/domain/entities/notification*.go
- Resend rate limit: 2 req/s — нужен internal queue с throttling
- Webhook signature verification обязательна (Svix)
- Все emails должны пройти CSS inlining для совместимости с email-клиентами

## Out of Scope
- Push notifications (APNs/FCM) — отдельный план
- SMS канал — отдельный план
- In-app notifications (WebSocket real-time) — отдельный план
- Email builder UI — frontend concern
- Multi-tenant notifications — не нужно на старте

## Dependencies (External)
- `github.com/resend/resend-go/v3` — Resend SDK
- `github.com/vanng822/go-premailer` — CSS inlining для email

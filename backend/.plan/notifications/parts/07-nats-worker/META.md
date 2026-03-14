# Part 07: NATS Worker

- **Status**: done
- **Dependencies**: 03, 05
- **Parallel**: with 09
- **Delegatable**: yes
- **Size**: L
- **Agent**: auto
- **Branch**: feat/notification-worker

## Goal
Реализовать NATS JetStream consumer для async dispatch нотификаций с retry, backoff, dead letter queue и throttling.

## Files Affected
- internal/notification/infrastructure/messaging/publisher.go
- internal/notification/infrastructure/messaging/consumer.go
- internal/notification/infrastructure/messaging/stream.go
- internal/notification/infrastructure/messaging/doc.go
- internal/notification/infrastructure/messaging/MODULE.md

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | JetStream stream config (notifications, subjects, retention) | todo |
| 02 | NotificationPublisher (publish notification event to NATS) | todo |
| 03 | NotificationConsumer (subscribe, process, ack/nak) | todo |
| 04 | Dispatch logic (route to provider by channel) | todo |
| 05 | Retry с backoff (1s, 5s, 30s, 2m, 10m) | todo |
| 06 | DLQ via advisory subscription | todo |
| 07 | Rate limiting coordination (Resend 2 req/s) | todo |
| 08 | Status updates (queued → sent/failed) | todo |
| 09 | Graceful shutdown (drain consumer) | todo |
| 10 | doc.go + MODULE.md | todo |
| 11 | Unit тесты для consumer logic | todo |

## Notes
- Stream: "NOTIFICATIONS", subjects: ["notifications.send.>", "notifications.status.>"]
- Consumer: durable, deliver policy: all, ack_wait: 30s
- MaxDeliver: 5, BackOff: [1s, 5s, 30s, 2m, 10m]
- DLQ: subscribe to $JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.NOTIFICATIONS.*
- Publisher используется из SendNotificationHandler (part 05)
- Consumer вызывает NotificationSender.Send() и обновляет статус
- MODULE.md обязателен — сложная логика с retry/DLQ
- Skill hint: go-senior-developer, backend-patterns

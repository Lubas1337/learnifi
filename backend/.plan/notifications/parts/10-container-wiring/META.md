# Part 10: Container Wiring

- **Status**: done
- **Dependencies**: 03, 07, 08, 09
- **Parallel**: -
- **Delegatable**: yes
- **Size**: M
- **Agent**: auto
- **Branch**: feat/notification-wiring

## Goal
Собрать DI container для notification module, зарегистрировать routes в router, интегрировать с app container.

## Files Affected
- internal/notification/container.go
- internal/app/container.go (добавить NotificationContainer)
- internal/infrastructure/http/router.go (добавить notification routes)

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | notification.Container struct (аналог ai.Container) | todo |
| 02 | NewContainer(cfg, pool, js, logger) constructor | todo |
| 03 | Wiring: registry → provider → commands → queries → handlers | todo |
| 04 | Интеграция в app.Container | todo |
| 05 | Route registration в router.go | todo |
| 06 | Worker startup (consumer.Start) | todo |
| 07 | Graceful shutdown для worker | todo |

## Notes
- Паттерн: аналог internal/ai/container.go
- Container содержит: NotificationHandler, WebhookHandler, Consumer
- Routes: /api/v1/notifications/..., /webhooks/resend
- Webhook route БЕЗ Auth middleware (внешний callback)
- Consumer запускается как горутина в main
- Skill hint: go-senior-developer

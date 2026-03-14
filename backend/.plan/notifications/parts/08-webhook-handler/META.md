# Part 08: Webhook Handler

- **Status**: done
- **Dependencies**: 04
- **Parallel**: with 05
- **Delegatable**: yes
- **Size**: M
- **Agent**: auto
- **Branch**: feat/notification-webhooks

## Goal
Реализовать HTTP handler для Resend delivery webhooks. Верификация подписи, парсинг event, обновление статуса нотификации.

## Files Affected
- internal/notification/infrastructure/http/handlers/webhook_handler.go
- internal/notification/infrastructure/http/handlers/webhook_handler_test.go

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | WebhookHandler struct + constructor | todo |
| 02 | HandleResendWebhook (read body, verify signature) | todo |
| 03 | Event parsing (email.delivered, email.bounced, etc.) | todo |
| 04 | Status mapping (Resend event → NotificationStatus) | todo |
| 05 | DB update (find by provider_ref, update status) | todo |
| 06 | Unit тесты с mock webhook payload | todo |

## Notes
- Svix verification: headers svix-id, svix-timestamp, svix-signature
- Resend SDK: client.Webhooks.Verify(opts)
- Event mapping: email.sent→StatusSent, email.delivered→StatusDelivered, email.bounced→StatusFailed, email.failed→StatusFailed
- Raw body нужен для signature verification — читать ДО json.Decode
- Return 200 сразу, обработка может быть async через NATS
- Webhook secret хранится в NotificationConfig
- Skill hint: backend-patterns, go-senior-developer

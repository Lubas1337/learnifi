# Part 03: Resend Adapter

- **Status**: done
- **Dependencies**: 01
- **Parallel**: -
- **Delegatable**: yes
- **Size**: M
- **Agent**: auto
- **Branch**: feat/notification-resend

## Goal
Реализовать Resend adapter, который implements NotificationSender порт. Обёртка над resend-go SDK с retry, rate limiting и proper error mapping.

## Files Affected
- internal/notification/infrastructure/providers/resend.go
- internal/notification/infrastructure/providers/resend_test.go
- internal/notification/infrastructure/providers/registry.go (регистрация resend factory)
- go.mod (добавить resend-go/v3)

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | ResendSender struct (implements NotificationSender) | todo |
| 02 | Send method: map Notification → SendEmailRequest | todo |
| 03 | Error mapping: Resend errors → domain errors | todo |
| 04 | Rate limiting (2 req/s через golang.org/x/time/rate) | todo |
| 05 | Регистрация factory в registry | todo |
| 06 | Unit тесты с mock Resend client | todo |

## Notes
- `go get github.com/resend/resend-go/v3`
- SendEmailRequest: To, From, Subject, Html, Text, Tags, Headers
- ProviderRef = Resend email ID (из SendEmailResponse)
- Rate limiter: golang.org/x/time/rate (уже в go.mod) — 2 req/s burst 5
- Error mapping: 429 → retry, 422 → ErrInvalidInput, 500 → ErrProviderUnavailable
- Skill hint: go-senior-developer

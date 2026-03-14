# Part 01: Config + Provider Registry

- **Status**: done
- **Dependencies**: -
- **Parallel**: with 02, 04
- **Delegatable**: yes
- **Size**: M
- **Agent**: auto
- **Branch**: feat/notification-config-registry

## Goal
Создать NotificationConfig, SenderRegistry (factory pattern) и LogSender заглушку. Аналог AI provider registry.

## Files Affected
- internal/config/config.go (добавить Notification секцию)
- internal/notification/infrastructure/providers/registry.go
- internal/notification/infrastructure/providers/config.go
- internal/notification/infrastructure/providers/log_sender.go
- internal/notification/infrastructure/providers/doc.go

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | NotificationConfig struct в config.go | done |
| 02 | Env overrides для notification config | done |
| 03 | SenderRegistry + SenderFactory (factory pattern) | done |
| 04 | ProviderConfig (APIKey, FromEmail, FromName, Extra) | done |
| 05 | LogSender — заглушка для dev/test | done |
| 06 | doc.go для providers пакета | done |
| 07 | Unit тесты для registry | done |

## Notes
- Паттерн: аналог `internal/ai/infrastructure/providers/registry.go`
- Config: from_email, from_name, default_provider, providers list
- Env vars: NOTIFICATION_FROM_EMAIL, NOTIFICATION_FROM_NAME, NOTIFICATION_PROVIDER, RESEND_API_KEY
- LogSender логирует вместо отправки (как LogEmailSender в auth)
- Skill hint: go-senior-developer, go-google-style-guide

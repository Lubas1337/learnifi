# Part 02: APNs Config + Adapter

- **Status**: done
- **Dependencies**: -
- **Parallel**: with 01
- **Delegatable**: yes
- **Size**: M
- **Agent**: auto
- **Branch**: feat/apns-adapter

## Goal
Создать APNs adapter (implements NotificationSender для channel push), конфигурацию и зарегистрировать в SenderRegistry.

## Files Affected
- internal/notification/infrastructure/providers/apns.go
- internal/notification/infrastructure/providers/apns_test.go
- internal/notification/infrastructure/providers/registry.go (добавить apns factory)
- internal/config/config.go (добавить APNs секцию в NotificationConfig)
- go.mod (добавить sideshow/apns2)

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | APNsConfig struct (KeyPath, KeyID, TeamID, BundleID, Environment) | todo |
| 02 | Env overrides (APNS_KEY_PATH, APNS_KEY_ID, APNS_TEAM_ID, APNS_BUNDLE_ID, APNS_ENV) | todo |
| 03 | APNsSender struct (apns2.Client, token.Token) | todo |
| 04 | Send method: map Notification → apns2.Notification (payload builder) | todo |
| 05 | Error handling: 410 Gone → signal to delete token | todo |
| 06 | Register "apns" factory in SenderRegistry | todo |
| 07 | Unit тесты | todo |

## Notes
- `go get github.com/sideshow/apns2`
- JWT auth: token.AuthKeyFromFile(".p8"), token.Token{AuthKey, KeyID, TeamID}
- Payload: alert(title, body), badge, sound("default"), category, thread-id
- Device token из notification.Metadata["device_token"]
- Environment: Development() / Production() на client
- 410 Gone → return special error (ErrDeviceTokenInvalid) для consumer
- Reuse single apns2.Client (HTTP/2 connection pooling)
- Skill hint: go-senior-developer

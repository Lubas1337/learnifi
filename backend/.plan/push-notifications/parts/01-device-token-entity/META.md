# Part 01: Device Token Entity + DB

- **Status**: done
- **Dependencies**: -
- **Parallel**: with 02
- **Delegatable**: yes
- **Size**: M
- **Agent**: auto
- **Branch**: feat/device-tokens

## Goal
Создать DeviceToken entity, repository interface, SQL миграцию и PostgreSQL adapter для хранения device tokens.

## Files Affected
- internal/domain/entities/device_token.go
- internal/domain/repositories/device_token_repository.go
- migrations/00005_device_tokens.sql
- internal/notification/infrastructure/persistence/device_token_postgres.go

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | DeviceToken entity (user_id, token, platform, environment, created_at, updated_at) | todo |
| 02 | DeviceTokenRepository interface (FindByUserID, Create, Delete, DeleteByToken) | todo |
| 03 | SQL миграция: device_tokens table + indexes | todo |
| 04 | DeviceTokenPostgres adapter (pgx) | todo |
| 05 | Unit тесты (если возможно без DB) | todo |

## Notes
- Platform: "ios" (позже "android", "web")
- Environment: "sandbox" / "production"
- Token: 64-char hex string
- UNIQUE(token) — один токен = одно устройство
- ON DELETE CASCADE от users
- Upsert: если token уже есть, обновить user_id и updated_at
- Skill hint: go-senior-developer

# Part 03: Device Registration API

- **Status**: done
- **Dependencies**: 01
- **Parallel**: with 04
- **Delegatable**: yes
- **Size**: M
- **Agent**: auto
- **Branch**: feat/device-registration

## Goal
Создать HTTP endpoints для регистрации и удаления device tokens.

## Files Affected
- internal/notification/infrastructure/http/handlers/device_handler.go
- internal/notification/infrastructure/http/handlers/device_handler_test.go

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | DeviceHandler struct + constructor | todo |
| 02 | POST /devices — регистрация device token | todo |
| 03 | DELETE /devices/:token — удаление device token | todo |
| 04 | GET /devices — список устройств пользователя | todo |
| 05 | Request/Response DTOs | todo |
| 06 | Unit тесты | todo |

## Notes
- Все endpoints за Auth middleware
- POST /devices: { "token": "hex...", "platform": "ios", "environment": "production" }
- Upsert: повторный POST с тем же token обновляет user_id
- DELETE по token value (не по ID)
- iOS отправляет token на каждый launch — upsert обязателен
- Skill hint: api-design, backend-patterns

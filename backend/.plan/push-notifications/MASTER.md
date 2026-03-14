# Plan: Push Notifications

## Vision
Расширить notification module поддержкой iOS push через APNs с device token management, multi-device dispatch и auto-cleanup невалидных токенов.

## Goals
1. Device token CRUD — entity, repository, PostgreSQL миграция, REST API
2. APNs adapter через sideshow/apns2 с JWT (.p8) auth и payload builder
3. Multi-channel consumer routing — один consumer обрабатывает email и push
4. Auto-cleanup invalid device tokens при получении 410 Gone от APNs

## Parts

| # | Part | Status | Depends | Parallel | Size | Agent |
|---|------|--------|---------|----------|------|-------|
| 01 | Device Token Entity + DB | done | - | with 02 | M | auto |
| 02 | APNs Config + Adapter | done | - | with 01 | M | auto |
| 03 | Device Registration API | done | 01 | with 04 | M | auto |
| 04 | Multi-Channel Consumer | done | 01, 02 | with 03 | M | auto |
| 05 | Container Wiring | done | 02, 03, 04 | - | S | none |

## Research
- [000-pre-plan.md](research/000-pre-plan.md) — APNs SDK, Go libraries, device token management

## Constraints
- Расширение существующего notification module (не новый модуль)
- JWT auth (token-based) — .p8 key, не certificate-based
- Device tokens разные для sandbox/production — хранить environment
- 410 Gone от APNs = немедленно удалить device token
- Один consumer с routing по channel (не consumer per channel)

## Out of Scope
- FCM (Android push) — отдельный план
- Web Push — отдельный план
- Rich push notifications (images, actions) — итерация 2
- VoIP push — отдельно

## Dependencies (External)
- `github.com/sideshow/apns2` — APNs Go SDK (v0.25.0)

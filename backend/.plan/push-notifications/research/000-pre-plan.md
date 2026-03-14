# Pre-Plan Research: Push Notifications

## Date: 2026-03-14

## Существующая инфраструктура
- `entities.ChannelPush` — уже определён
- `NotificationSender` interface — Send(ctx, notification) + Channel()
- `SenderRegistry` — factory pattern, можно добавить APNs provider
- NATS consumer — один sender, нужен routing по channel
- Config — NotificationConfig с providers list
- Нет device token storage

## APNs Go SDK
- **sideshow/apns2** (3.2k stars, v0.25.0) — de-facto стандарт
- JWT auth (.p8 key): ES256, KeyID, TeamID, auto-refresh <60 min
- HTTP/2 multiplexing, ~4000 pushes/sec
- Payload builder: alert, badge, sound, category, thread-id
- Max payload: 4096 bytes
- Environments: sandbox / production

## Решения

| Решение | Выбор | Причина |
|---------|-------|---------|
| APNs SDK | sideshow/apns2 | Единственный активный Go SDK, 3.2k stars |
| Auth | JWT (.p8) | Рекомендован Apple, один ключ на все apps |
| Consumer | Один с routing | Проще, достаточно для старта |
| Token cleanup | В APNs adapter (410) | Синхронный ответ, не нужен cron |
| Multi-device | В consumer | Async, не блокирует API |

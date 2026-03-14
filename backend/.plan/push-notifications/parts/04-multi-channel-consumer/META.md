# Part 04: Multi-Channel Consumer

- **Status**: done
- **Dependencies**: 01, 02
- **Parallel**: with 03
- **Delegatable**: yes
- **Size**: M
- **Agent**: auto
- **Branch**: feat/multi-channel-consumer

## Goal
Рефакторинг NATS consumer для поддержки multi-channel dispatch. Email идёт через текущий sender, push — через APNs с multi-device fan-out.

## Files Affected
- internal/notification/infrastructure/messaging/consumer.go (рефакторинг)
- internal/notification/infrastructure/messaging/consumer_test.go

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | SenderRouter — маршрутизация по channel к нужному sender | todo |
| 02 | Multi-device dispatch для push: найти все device tokens, отправить на каждый | todo |
| 03 | Обработка 410 Gone — удалить невалидный token из DB | todo |
| 04 | Рефакторинг Consumer: принимать map[Channel]NotificationSender | todo |
| 05 | Unit тесты | todo |

## Notes
- Consumer принимает map[entities.Channel]ports.NotificationSender вместо одного sender
- Для push: lookup device tokens по user_id → fan-out на каждый token
- Notification.Metadata["device_token"] устанавливается consumer для каждого device
- 410 Gone (ErrDeviceTokenInvalid) → repo.DeleteByToken
- Email: один вызов sender.Send (как сейчас)
- Push: N вызовов sender.Send (по количеству устройств)
- Skill hint: go-senior-developer

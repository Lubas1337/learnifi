# Notification Messaging (NATS JetStream)

## Назначение
Async dispatch нотификаций через NATS JetStream: publish события при создании нотификации, consume и отправлять через провайдер.

## Архитектура

```
SendNotificationHandler -> Publisher.PublishSend() -> NATS Stream "NOTIFICATIONS"
                                                           |
Consumer.handleMessage() <--- JetStream consumer <----------+
       |
       +-> NotificationRepository.FindByID()
       +-> notification.MarkQueued() -> repo.Update()
       +-> NotificationSender.Send()
       +-> notification.MarkSent() -> repo.Update()
```

### Компоненты:
- **stream.go** — конфигурация JetStream stream (WorkQueue retention, 7d TTL)
- **publisher.go** — публикация `NotificationEvent` в subject `notifications.send`
- **consumer.go** — durable consumer с обработкой сообщений и retry

## Retry-стратегия
- MaxDeliver: 5 попыток
- BackOff: [1s, 5s, 30s, 2m, 10m] — экспоненциальный с ограничением
- `msg.Term()` — для невалидных сообщений (ошибки десериализации), без повторов
- `msg.Nak()` / `msg.NakWithDelay()` — для ретрайабельных ошибок (DB/provider)
- `msg.Ack()` — успех или terminal-статус нотификации

## DLQ
После исчерпания MaxDeliver (5 попыток) JetStream автоматически прекращает доставку.
Для DLQ-сценария можно добавить advisory stream или отдельный subject для failed-нотификаций.

## Зависимости
- `github.com/nats-io/nats.go/jetstream` — JetStream API
- `lubax.net/internal/application/ports.NotificationSender` — провайдер отправки
- `lubax.net/internal/domain/repositories.NotificationRepository` — хранение нотификаций

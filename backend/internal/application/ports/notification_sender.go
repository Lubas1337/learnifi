package ports

import (
	"context"

	"lubax.net/internal/domain/entities"
)

// SendResult содержит результат отправки нотификации провайдером.
type SendResult struct {
	ProviderRef string
}

// NotificationSender определяет контракт для провайдеров отправки нотификаций.
// Каждый провайдер (Resend, APNs) реализует этот интерфейс.
type NotificationSender interface {
	Send(ctx context.Context, notification *entities.Notification) (SendResult, error)
	Channel() entities.Channel
}

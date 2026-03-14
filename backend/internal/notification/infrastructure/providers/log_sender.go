package providers

import (
	"context"
	"log/slog"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
)

// LogSender отправляет нотификации в лог (для разработки и тестирования).
type LogSender struct {
	fromEmail string
	logger    *slog.Logger
}

// NewLogSender создаёт LogSender с указанным адресом отправителя.
func NewLogSender(fromEmail string) *LogSender {
	return &LogSender{
		fromEmail: fromEmail,
		logger:    slog.Default(),
	}
}

// Send логирует нотификацию и возвращает результат.
func (s *LogSender) Send(_ context.Context, notification *entities.Notification) (ports.SendResult, error) {
	s.logger.Info("notification: send",
		"channel", notification.Channel,
		"type", notification.Type,
		"user_id", notification.UserID,
		"subject", notification.Subject,
		"from", s.fromEmail,
	)
	return ports.SendResult{ProviderRef: "log-" + notification.ID.String()}, nil
}

// Channel возвращает канал доставки (email).
func (s *LogSender) Channel() entities.Channel {
	return entities.ChannelEmail
}

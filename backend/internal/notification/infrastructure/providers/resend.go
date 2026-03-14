package providers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/resend/resend-go/v3"
	"golang.org/x/time/rate"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
)

// ErrAPIKeyRequired возвращается если API key не предоставлен.
var ErrAPIKeyRequired = errors.New("api key required")

// ResendSender реализует NotificationSender через Resend API.
type ResendSender struct {
	client    *resend.Client
	fromEmail string
	fromName  string
	limiter   *rate.Limiter
	logger    *slog.Logger
}

// NewResendSender создаёт ResendSender с rate limiting.
func NewResendSender(apiKey, fromEmail, fromName string) *ResendSender {
	return &ResendSender{
		client:    resend.NewClient(apiKey),
		fromEmail: fromEmail,
		fromName:  fromName,
		limiter:   rate.NewLimiter(rate.Limit(2), 5), // 2 req/s, burst 5
		logger:    slog.Default(),
	}
}

// Send отправляет email-нотификацию через Resend API.
func (s *ResendSender) Send(ctx context.Context, notification *entities.Notification) (ports.SendResult, error) {
	if err := s.limiter.Wait(ctx); err != nil {
		return ports.SendResult{}, fmt.Errorf("resend.send: rate limit: %w", err)
	}

	from := s.fromEmail
	if s.fromName != "" {
		from = fmt.Sprintf("%s <%s>", s.fromName, s.fromEmail)
	}

	to := notification.Metadata["to"]
	if to == "" {
		return ports.SendResult{}, domainerrors.NewDomainError(
			"resend.send",
			domainerrors.ErrInvalidInput,
		)
	}

	req := &resend.SendEmailRequest{
		From:    from,
		To:      []string{to},
		Subject: notification.Subject,
		Html:    notification.Body,
	}

	if text, ok := notification.Metadata["text"]; ok {
		req.Text = text
	}

	resp, err := s.client.Emails.SendWithContext(ctx, req)
	if err != nil {
		s.logger.Error("resend: send failed",
			"notification_id", notification.ID,
			"error", err,
		)
		return ports.SendResult{}, domainerrors.NewDomainError(
			"resend.send",
			domainerrors.ErrProviderUnavailable,
		)
	}

	s.logger.Info("resend: sent",
		"notification_id", notification.ID,
		"resend_id", resp.Id,
	)

	return ports.SendResult{ProviderRef: resp.Id}, nil
}

// Channel возвращает канал доставки (email).
func (s *ResendSender) Channel() entities.Channel {
	return entities.ChannelEmail
}

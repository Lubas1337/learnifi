package external

import (
	"context"
	"log/slog"
)

// LogEmailSender — заглушка, логирует отправку email.
// Заменяется на SMTP/SendGrid/SES адаптер в продакшене.
type LogEmailSender struct {
	logger  *slog.Logger
	baseURL string
}

// NewLogEmailSender создаёт LogEmailSender.
func NewLogEmailSender(logger *slog.Logger, baseURL string) *LogEmailSender {
	return &LogEmailSender{logger: logger, baseURL: baseURL}
}

func (s *LogEmailSender) SendVerification(_ context.Context, to, token string) error {
	s.logger.Info("email: verification",
		"to", to,
		"link", s.baseURL+"/auth/verify-email?token="+token,
	)
	return nil
}

func (s *LogEmailSender) SendPasswordReset(_ context.Context, to, token string) error {
	s.logger.Info("email: password reset",
		"to", to,
		"link", s.baseURL+"/auth/reset-password?token="+token,
	)
	return nil
}

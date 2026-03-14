package adapters

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	notifcmd "lubax.net/internal/notification/application/commands"
)

// NotificationEmailAdapter реализует старый интерфейс ports.EmailSender,
// делегируя отправку через notification-модуль (SendNotificationHandler).
type NotificationEmailAdapter struct {
	sendHandler *notifcmd.SendNotificationHandler
	baseURL     string
}

// NewNotificationEmailAdapter создаёт адаптер.
func NewNotificationEmailAdapter(
	sendHandler *notifcmd.SendNotificationHandler,
	baseURL string,
) *NotificationEmailAdapter {
	return &NotificationEmailAdapter{
		sendHandler: sendHandler,
		baseURL:     baseURL,
	}
}

// SendVerification отправляет email для верификации через notification-модуль.
func (a *NotificationEmailAdapter) SendVerification(ctx context.Context, to, token string) error {
	cmd := notifcmd.SendNotificationCommand{
		UserID:       uuid.Nil,
		Channel:      entities.ChannelEmail,
		Type:         entities.TypeTransactional,
		TemplateName: "verification",
		Subject:      "Verify your email",
		Body:         "Please verify your email address",
		Vars: map[string]string{
			"VerificationURL": a.baseURL + "/auth/verify-email?token=" + token,
		},
		Metadata: map[string]string{
			"to": to,
		},
	}

	_, err := a.sendHandler.Handle(ctx, cmd)
	if err != nil {
		return fmt.Errorf("send verification email: %w", err)
	}
	return nil
}

// SendPasswordReset отправляет email для сброса пароля через notification-модуль.
func (a *NotificationEmailAdapter) SendPasswordReset(ctx context.Context, to, token string) error {
	cmd := notifcmd.SendNotificationCommand{
		UserID:       uuid.Nil,
		Channel:      entities.ChannelEmail,
		Type:         entities.TypeTransactional,
		TemplateName: "password_reset",
		Subject:      "Reset your password",
		Body:         "You requested a password reset",
		Vars: map[string]string{
			"ResetURL": a.baseURL + "/auth/reset-password?token=" + token,
		},
		Metadata: map[string]string{
			"to": to,
		},
	}

	_, err := a.sendHandler.Handle(ctx, cmd)
	if err != nil {
		return fmt.Errorf("send password reset email: %w", err)
	}
	return nil
}

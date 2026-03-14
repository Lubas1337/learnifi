package commands

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
	"lubax.net/internal/domain/repositories"
)

// SendNotificationCommand содержит данные для отправки нотификации.
type SendNotificationCommand struct {
	UserID       uuid.UUID
	Channel      entities.Channel
	Type         entities.NotificationType
	TemplateName string
	Subject      string
	Body         string
	Vars         map[string]string
	Metadata     map[string]string
}

// SendNotificationResult содержит результат отправки.
type SendNotificationResult struct {
	NotificationID uuid.UUID
	Status         entities.NotificationStatus
}

// SendNotificationHandler обрабатывает отправку нотификации.
type SendNotificationHandler struct {
	notifRepo repositories.NotificationRepository
	prefRepo  repositories.PreferenceRepository
	renderer  ports.TemplateRenderer
	logger    *slog.Logger
}

// NewSendNotificationHandler создаёт SendNotificationHandler.
func NewSendNotificationHandler(
	notifRepo repositories.NotificationRepository,
	prefRepo repositories.PreferenceRepository,
	renderer ports.TemplateRenderer,
	logger *slog.Logger,
) *SendNotificationHandler {
	return &SendNotificationHandler{
		notifRepo: notifRepo,
		prefRepo:  prefRepo,
		renderer:  renderer,
		logger:    logger,
	}
}

// Handle создаёт нотификацию, проверяя preferences и рендеря шаблон при необходимости.
func (h *SendNotificationHandler) Handle(ctx context.Context, cmd SendNotificationCommand) (SendNotificationResult, error) {
	prefs, err := h.prefRepo.FindByUserAndType(ctx, cmd.UserID, cmd.Type)
	if err != nil {
		return SendNotificationResult{}, fmt.Errorf("send notification: get preferences: %w", err)
	}

	if isChannelDisabled(prefs, cmd.Channel) {
		return SendNotificationResult{}, domainerrors.NewDomainError(
			"send_notification",
			domainerrors.ErrChannelDisabled,
		)
	}

	subject := cmd.Subject
	body := cmd.Body
	metadata := cmd.Metadata
	if metadata == nil {
		metadata = make(map[string]string)
	}

	if cmd.TemplateName != "" {
		tmpl, templateErr := entities.NewNotificationTemplate(cmd.TemplateName, cmd.Channel, cmd.Subject, cmd.Body)
		if templateErr != nil {
			return SendNotificationResult{}, fmt.Errorf("send notification: create template: %w", templateErr)
		}

		if cmd.Vars != nil {
			tmpl = tmpl.WithVars(cmd.Vars)
		}

		rendered, renderErr := h.renderer.Render(tmpl)
		if renderErr != nil {
			return SendNotificationResult{}, fmt.Errorf("send notification: render: %w", renderErr)
		}

		subject = rendered.Subject
		body = rendered.HTML
		metadata["text"] = rendered.Text
	}

	notification := entities.NewNotification(cmd.UserID, cmd.Channel, cmd.Type, subject, body)
	notification = notification.WithMetadata(metadata)

	if err := h.notifRepo.Create(ctx, &notification); err != nil {
		return SendNotificationResult{}, fmt.Errorf("send notification: save: %w", err)
	}

	h.logger.Info("notification created",
		"id", notification.ID,
		"user_id", cmd.UserID,
		"channel", cmd.Channel,
		"type", cmd.Type,
	)

	return SendNotificationResult{
		NotificationID: notification.ID,
		Status:         notification.Status,
	}, nil
}

func isChannelDisabled(prefs []*entities.NotificationPreference, channel entities.Channel) bool {
	for _, p := range prefs {
		if p.Channel == channel && !p.Enabled {
			return true
		}
	}
	return false
}

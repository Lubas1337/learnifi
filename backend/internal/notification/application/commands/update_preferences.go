package commands

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/domain/repositories"
)

// UpdatePreferencesCommand содержит данные для обновления настроек нотификаций.
type UpdatePreferencesCommand struct {
	UserID  uuid.UUID
	Type    entities.NotificationType
	Channel entities.Channel
	Enabled bool
}

// UpdatePreferencesHandler обрабатывает обновление настроек нотификаций.
type UpdatePreferencesHandler struct {
	prefRepo repositories.PreferenceRepository
	logger   *slog.Logger
}

// NewUpdatePreferencesHandler создаёт UpdatePreferencesHandler.
func NewUpdatePreferencesHandler(prefRepo repositories.PreferenceRepository, logger *slog.Logger) *UpdatePreferencesHandler {
	return &UpdatePreferencesHandler{prefRepo: prefRepo, logger: logger}
}

// Handle обновляет или создаёт настройку нотификации для пользователя.
func (h *UpdatePreferencesHandler) Handle(ctx context.Context, cmd UpdatePreferencesCommand) error {
	pref := entities.NewNotificationPreference(cmd.UserID, cmd.Type, cmd.Channel, cmd.Enabled)
	if err := h.prefRepo.Upsert(ctx, &pref); err != nil {
		return fmt.Errorf("update preferences: %w", err)
	}

	h.logger.Info("notification preference updated",
		"user_id", cmd.UserID,
		"type", cmd.Type,
		"channel", cmd.Channel,
		"enabled", cmd.Enabled,
	)
	return nil
}

package commands

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"lubax.net/internal/domain/repositories"
)

// LogoutUserHandler оркестрирует выход пользователя (revoke всех сессий).
type LogoutUserHandler struct {
	sessions repositories.SessionRepository
	logger   *slog.Logger
}

// NewLogoutUserHandler создаёт handler.
func NewLogoutUserHandler(sessions repositories.SessionRepository, logger *slog.Logger) *LogoutUserHandler {
	return &LogoutUserHandler{
		sessions: sessions,
		logger:   logger,
	}
}

// Handle revokes все сессии пользователя.
func (h *LogoutUserHandler) Handle(ctx context.Context, userID uuid.UUID) error {
	if err := h.sessions.RevokeAllByUser(ctx, userID); err != nil {
		return fmt.Errorf("logout_user: %w", err)
	}

	h.logger.Info("user logged out", "user_id", userID)
	return nil
}

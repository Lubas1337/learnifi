package commands

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	domainerrors "lubax.net/internal/domain/errors"
	"lubax.net/internal/domain/repositories"
)

// MarkReadCommand содержит данные для пометки нотификации как прочитанной.
type MarkReadCommand struct {
	NotificationID uuid.UUID
	UserID         uuid.UUID
}

// MarkReadHandler обрабатывает команду пометки нотификации как прочитанной.
type MarkReadHandler struct {
	notifRepo repositories.NotificationRepository
	logger    *slog.Logger
}

// NewMarkReadHandler создаёт MarkReadHandler.
func NewMarkReadHandler(notifRepo repositories.NotificationRepository, logger *slog.Logger) *MarkReadHandler {
	return &MarkReadHandler{notifRepo: notifRepo, logger: logger}
}

// Handle помечает нотификацию как прочитанную с проверкой принадлежности пользователю.
func (h *MarkReadHandler) Handle(ctx context.Context, cmd MarkReadCommand) error {
	notification, err := h.notifRepo.FindByID(ctx, cmd.NotificationID)
	if err != nil {
		return fmt.Errorf("mark read: find: %w", err)
	}

	if notification.UserID != cmd.UserID {
		return domainerrors.NewDomainError("mark_read", domainerrors.ErrForbidden)
	}

	if notification.IsTerminal() {
		return nil
	}

	updated := notification.MarkRead()
	if err := h.notifRepo.Update(ctx, &updated); err != nil {
		return fmt.Errorf("mark read: update: %w", err)
	}

	h.logger.Info("notification marked read", "id", cmd.NotificationID)
	return nil
}

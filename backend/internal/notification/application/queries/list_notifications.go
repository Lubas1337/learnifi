package queries

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/domain/repositories"
)

// ListNotificationsQuery содержит параметры запроса списка нотификаций.
type ListNotificationsQuery struct {
	UserID uuid.UUID
	Limit  int
	Offset int
}

// ListNotificationsResult содержит результат запроса списка нотификаций.
type ListNotificationsResult struct {
	Notifications []*entities.Notification
	Total         int64
}

// ListNotificationsHandler обрабатывает запрос списка нотификаций пользователя.
type ListNotificationsHandler struct {
	repo repositories.NotificationRepository
}

// NewListNotificationsHandler создаёт ListNotificationsHandler.
func NewListNotificationsHandler(repo repositories.NotificationRepository) *ListNotificationsHandler {
	return &ListNotificationsHandler{repo: repo}
}

// Handle выполняет запрос списка нотификаций с пагинацией.
func (h *ListNotificationsHandler) Handle(ctx context.Context, q ListNotificationsQuery) (ListNotificationsResult, error) {
	if q.Limit <= 0 {
		q.Limit = 20
	}
	if q.Limit > 100 {
		q.Limit = 100
	}

	notifications, err := h.repo.FindByUserID(ctx, q.UserID, q.Limit, q.Offset)
	if err != nil {
		return ListNotificationsResult{}, fmt.Errorf("list notifications: %w", err)
	}

	total, err := h.repo.CountByUserID(ctx, q.UserID)
	if err != nil {
		return ListNotificationsResult{}, fmt.Errorf("list notifications: count: %w", err)
	}

	return ListNotificationsResult{
		Notifications: notifications,
		Total:         total,
	}, nil
}

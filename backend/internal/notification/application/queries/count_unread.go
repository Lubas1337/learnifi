package queries

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// UnreadCounter определяет контракт для подсчёта непрочитанных нотификаций.
type UnreadCounter interface {
	CountUnreadByUserID(ctx context.Context, userID uuid.UUID) (int64, error)
}

// CountUnreadQuery содержит параметры запроса количества непрочитанных нотификаций.
type CountUnreadQuery struct {
	UserID uuid.UUID
}

// CountUnreadHandler обрабатывает запрос количества непрочитанных нотификаций.
type CountUnreadHandler struct {
	counter UnreadCounter
}

// NewCountUnreadHandler создаёт CountUnreadHandler.
func NewCountUnreadHandler(counter UnreadCounter) *CountUnreadHandler {
	return &CountUnreadHandler{counter: counter}
}

// Handle выполняет запрос количества непрочитанных нотификаций.
func (h *CountUnreadHandler) Handle(ctx context.Context, q CountUnreadQuery) (int64, error) {
	count, err := h.counter.CountUnreadByUserID(ctx, q.UserID)
	if err != nil {
		return 0, fmt.Errorf("count unread: %w", err)
	}
	return count, nil
}

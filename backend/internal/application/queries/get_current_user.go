package queries

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/domain/repositories"
)

// GetCurrentUserHandler возвращает текущего пользователя по ID из JWT claims.
type GetCurrentUserHandler struct {
	users repositories.UserRepository
}

// NewGetCurrentUserHandler создаёт handler.
func NewGetCurrentUserHandler(users repositories.UserRepository) *GetCurrentUserHandler {
	return &GetCurrentUserHandler{users: users}
}

// Handle возвращает пользователя по ID.
func (h *GetCurrentUserHandler) Handle(ctx context.Context, userID uuid.UUID) (*entities.User, error) {
	user, err := h.users.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get_current_user: %w", err)
	}
	return user, nil
}

package queries

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/domain/repositories"
)

// GetPreferencesQuery содержит параметры запроса настроек нотификаций.
type GetPreferencesQuery struct {
	UserID uuid.UUID
}

// GetPreferencesHandler обрабатывает запрос настроек нотификаций пользователя.
type GetPreferencesHandler struct {
	repo repositories.PreferenceRepository
}

// NewGetPreferencesHandler создаёт GetPreferencesHandler.
func NewGetPreferencesHandler(repo repositories.PreferenceRepository) *GetPreferencesHandler {
	return &GetPreferencesHandler{repo: repo}
}

// Handle выполняет запрос настроек нотификаций пользователя.
func (h *GetPreferencesHandler) Handle(ctx context.Context, q GetPreferencesQuery) ([]*entities.NotificationPreference, error) {
	prefs, err := h.repo.FindByUserID(ctx, q.UserID)
	if err != nil {
		return nil, fmt.Errorf("get preferences: %w", err)
	}
	return prefs, nil
}

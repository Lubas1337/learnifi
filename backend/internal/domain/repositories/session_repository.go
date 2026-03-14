package repositories

import (
	"context"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
)

// SessionRepository определяет контракт для хранения refresh-токен сессий.
type SessionRepository interface {
	Create(ctx context.Context, session *entities.Session) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Session, error)
	RevokeByID(ctx context.Context, id uuid.UUID) error
	RevokeByFamily(ctx context.Context, familyID uuid.UUID) error
	RevokeAllByUser(ctx context.Context, userID uuid.UUID) error
	DeleteExpired(ctx context.Context) (int64, error)
}

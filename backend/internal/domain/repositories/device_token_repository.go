package repositories

import (
	"context"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
)

// DeviceTokenRepository определяет контракт для хранения device tokens.
type DeviceTokenRepository interface {
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entities.DeviceToken, error)
	Upsert(ctx context.Context, dt *entities.DeviceToken) error
	DeleteByToken(ctx context.Context, token string) error
}

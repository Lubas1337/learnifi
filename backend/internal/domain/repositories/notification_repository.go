package repositories

import (
	"context"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
)

// NotificationRepository определяет контракт для хранения нотификаций.
type NotificationRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Notification, error)
	FindByProviderRef(ctx context.Context, providerRef string) (*entities.Notification, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.Notification, error)
	CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error)
	Create(ctx context.Context, notification *entities.Notification) error
	Update(ctx context.Context, notification *entities.Notification) error
}

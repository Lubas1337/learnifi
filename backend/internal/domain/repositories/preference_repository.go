package repositories

import (
	"context"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
)

// PreferenceRepository определяет контракт для хранения настроек нотификаций.
type PreferenceRepository interface {
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entities.NotificationPreference, error)
	FindByUserAndType(ctx context.Context, userID uuid.UUID, notifType entities.NotificationType) ([]*entities.NotificationPreference, error)
	Upsert(ctx context.Context, pref *entities.NotificationPreference) error
}

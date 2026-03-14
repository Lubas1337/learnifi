package entities

import (
	"time"

	"github.com/google/uuid"
)

// NotificationPreference — пользовательские настройки нотификаций per type/channel.
type NotificationPreference struct {
	ID        uuid.UUID        `json:"id"`
	UserID    uuid.UUID        `json:"user_id"`
	Type      NotificationType `json:"type"`
	Channel   Channel          `json:"channel"`
	Enabled   bool             `json:"enabled"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

// NewNotificationPreference создаёт новую настройку нотификации.
func NewNotificationPreference(userID uuid.UUID, notifType NotificationType, channel Channel, enabled bool) NotificationPreference {
	now := time.Now()
	return NotificationPreference{
		ID:        uuid.New(),
		UserID:    userID,
		Type:      notifType,
		Channel:   channel,
		Enabled:   enabled,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// SetEnabled возвращает копию настройки с обновлённым флагом enabled.
func (p NotificationPreference) SetEnabled(enabled bool) NotificationPreference {
	p.Enabled = enabled
	p.UpdatedAt = time.Now()
	return p
}

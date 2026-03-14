package entities

import (
	"time"

	"github.com/google/uuid"
)

// Channel определяет канал доставки нотификации.
type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelPush  Channel = "push"
	ChannelInApp Channel = "inapp"
)

// NotificationStatus определяет статус доставки нотификации.
type NotificationStatus string

const (
	StatusPending   NotificationStatus = "pending"
	StatusQueued    NotificationStatus = "queued"
	StatusSent      NotificationStatus = "sent"
	StatusDelivered NotificationStatus = "delivered"
	StatusFailed    NotificationStatus = "failed"
	StatusRead      NotificationStatus = "read"
)

// NotificationType определяет тип нотификации.
type NotificationType string

const (
	TypeTransactional NotificationType = "transactional"
	TypeMarketing     NotificationType = "marketing"
	TypeSystem        NotificationType = "system"
)

// Notification — агрегат нотификации.
type Notification struct {
	ID          uuid.UUID          `json:"id"`
	UserID      uuid.UUID          `json:"user_id"`
	Channel     Channel            `json:"channel"`
	Type        NotificationType   `json:"type"`
	Status      NotificationStatus `json:"status"`
	Subject     string             `json:"subject"`
	Body        string             `json:"body"`
	Metadata    map[string]string  `json:"metadata,omitempty"`
	ProviderRef string             `json:"provider_ref,omitempty"`
	FailReason  string             `json:"fail_reason,omitempty"`
	SentAt      *time.Time         `json:"sent_at,omitempty"`
	ReadAt      *time.Time         `json:"read_at,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// NewNotification создаёт новую нотификацию в статусе pending.
func NewNotification(userID uuid.UUID, channel Channel, notifType NotificationType, subject, body string) Notification {
	now := time.Now()
	return Notification{
		ID:        uuid.New(),
		UserID:    userID,
		Channel:   channel,
		Type:      notifType,
		Status:    StatusPending,
		Subject:   subject,
		Body:      body,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// WithMetadata возвращает копию нотификации с дополнительными метаданными.
func (n Notification) WithMetadata(metadata map[string]string) Notification {
	n.Metadata = metadata
	return n
}

// MarkQueued возвращает копию нотификации в статусе queued.
func (n Notification) MarkQueued() Notification {
	n.Status = StatusQueued
	n.UpdatedAt = time.Now()
	return n
}

// MarkSent возвращает копию нотификации в статусе sent.
func (n Notification) MarkSent(providerRef string) Notification {
	now := time.Now()
	n.Status = StatusSent
	n.ProviderRef = providerRef
	n.SentAt = &now
	n.UpdatedAt = now
	return n
}

// MarkDelivered возвращает копию нотификации в статусе delivered.
func (n Notification) MarkDelivered() Notification {
	n.Status = StatusDelivered
	n.UpdatedAt = time.Now()
	return n
}

// MarkFailed возвращает копию нотификации в статусе failed.
func (n Notification) MarkFailed(reason string) Notification {
	n.Status = StatusFailed
	n.FailReason = reason
	n.UpdatedAt = time.Now()
	return n
}

// MarkRead возвращает копию нотификации в статусе read.
func (n Notification) MarkRead() Notification {
	now := time.Now()
	n.Status = StatusRead
	n.ReadAt = &now
	n.UpdatedAt = now
	return n
}

// IsTerminal проверяет, находится ли нотификация в финальном статусе.
func (n Notification) IsTerminal() bool {
	return n.Status == StatusFailed || n.Status == StatusRead || n.Status == StatusDelivered
}

package events

import (
	"time"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
)

// Event — базовый интерфейс доменного события.
type Event interface {
	EventName() string
	OccurredAt() time.Time
}

// UserRegistered публикуется при регистрации нового пользователя.
type UserRegistered struct {
	UserID    uuid.UUID           `json:"user_id"`
	Email     string              `json:"email"`
	Provider  entities.AuthProvider `json:"provider"`
	Timestamp time.Time           `json:"timestamp"`
}

func (e UserRegistered) EventName() string    { return "user.registered" }
func (e UserRegistered) OccurredAt() time.Time { return e.Timestamp }

// NewUserRegistered создаёт событие регистрации.
func NewUserRegistered(user *entities.User) UserRegistered {
	return UserRegistered{
		UserID:    user.ID,
		Email:     user.Email,
		Provider:  user.Provider,
		Timestamp: time.Now(),
	}
}

// UserLoggedIn публикуется при успешном входе.
type UserLoggedIn struct {
	UserID     uuid.UUID `json:"user_id"`
	DeviceInfo string    `json:"device_info,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
}

func (e UserLoggedIn) EventName() string    { return "user.logged_in" }
func (e UserLoggedIn) OccurredAt() time.Time { return e.Timestamp }

// UserLoggedOut публикуется при выходе.
type UserLoggedOut struct {
	UserID    uuid.UUID `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
}

func (e UserLoggedOut) EventName() string    { return "user.logged_out" }
func (e UserLoggedOut) OccurredAt() time.Time { return e.Timestamp }

// TokenRefreshed публикуется при обновлении токенов.
type TokenRefreshed struct {
	UserID    uuid.UUID `json:"user_id"`
	SessionID uuid.UUID `json:"session_id"`
	Timestamp time.Time `json:"timestamp"`
}

func (e TokenRefreshed) EventName() string    { return "token.refreshed" }
func (e TokenRefreshed) OccurredAt() time.Time { return e.Timestamp }

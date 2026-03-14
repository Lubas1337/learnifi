package entities

import (
	"time"

	"github.com/google/uuid"
)

// Session представляет refresh-токен сессию пользователя.
type Session struct {
	ID               uuid.UUID `json:"id"`
	UserID           uuid.UUID `json:"user_id"`
	RefreshTokenHash string    `json:"-"`
	FamilyID         uuid.UUID `json:"-"`
	DeviceInfo       string    `json:"device_info,omitempty"`
	Revoked          bool      `json:"-"`
	ExpiresAt        time.Time `json:"expires_at"`
	CreatedAt        time.Time `json:"created_at"`
}

// NewSession создаёт новую сессию.
func NewSession(userID uuid.UUID, refreshTokenHash, deviceInfo string, ttl time.Duration) Session {
	now := time.Now()
	familyID := uuid.New()
	return Session{
		ID:               uuid.New(),
		UserID:           userID,
		RefreshTokenHash: refreshTokenHash,
		FamilyID:         familyID,
		DeviceInfo:       deviceInfo,
		ExpiresAt:        now.Add(ttl),
		CreatedAt:        now,
	}
}

// NewRotatedSession создаёт новую сессию в той же token family (при rotation).
func NewRotatedSession(userID, familyID uuid.UUID, refreshTokenHash, deviceInfo string, ttl time.Duration) Session {
	now := time.Now()
	return Session{
		ID:               uuid.New(),
		UserID:           userID,
		RefreshTokenHash: refreshTokenHash,
		FamilyID:         familyID,
		DeviceInfo:       deviceInfo,
		ExpiresAt:        now.Add(ttl),
		CreatedAt:        now,
	}
}

// IsExpired проверяет, истекла ли сессия.
func (s Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// IsValid проверяет, что сессия активна и не истекла.
func (s Session) IsValid() bool {
	return !s.Revoked && !s.IsExpired()
}

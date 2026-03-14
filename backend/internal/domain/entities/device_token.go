package entities

import (
	"time"

	"github.com/google/uuid"
)

// Platform определяет платформу устройства.
type Platform string

const (
	PlatformIOS     Platform = "ios"
	PlatformAndroid Platform = "android"
)

// APNsEnvironment определяет APNs среду.
type APNsEnvironment string

const (
	APNsProduction APNsEnvironment = "production"
	APNsSandbox    APNsEnvironment = "sandbox"
)

// DeviceToken — устройство пользователя для push notifications.
type DeviceToken struct {
	ID          uuid.UUID       `json:"id"`
	UserID      uuid.UUID       `json:"user_id"`
	Token       string          `json:"token"`
	Platform    Platform        `json:"platform"`
	Environment APNsEnvironment `json:"environment"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// NewDeviceToken создаёт новый DeviceToken.
func NewDeviceToken(userID uuid.UUID, token string, platform Platform, env APNsEnvironment) DeviceToken {
	now := time.Now()
	return DeviceToken{
		ID:          uuid.New(),
		UserID:      userID,
		Token:       token,
		Platform:    platform,
		Environment: env,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

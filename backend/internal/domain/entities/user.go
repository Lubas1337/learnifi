package entities

import (
	"time"

	"github.com/google/uuid"
)

// Role определяет роль пользователя в системе.
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// AuthProvider определяет способ аутентификации.
type AuthProvider string

const (
	AuthProviderEmail  AuthProvider = "email"
	AuthProviderGoogle AuthProvider = "google"
	AuthProviderApple  AuthProvider = "apple"
)

// User — агрегат пользователя.
type User struct {
	ID            uuid.UUID    `json:"id"`
	Email         string       `json:"email"`
	PasswordHash  string       `json:"-"`
	Role          Role         `json:"role"`
	EmailVerified bool         `json:"email_verified"`
	Provider      AuthProvider `json:"provider"`
	ProviderID    string       `json:"-"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

// NewUser создаёт нового пользователя с email/password.
func NewUser(email, passwordHash string) User {
	now := time.Now()
	return User{
		ID:            uuid.New(),
		Email:         email,
		PasswordHash:  passwordHash,
		Role:          RoleUser,
		EmailVerified: false,
		Provider:      AuthProviderEmail,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

// NewSocialUser создаёт пользователя через social login.
func NewSocialUser(email string, provider AuthProvider, providerID string) User {
	now := time.Now()
	return User{
		ID:            uuid.New(),
		Email:         email,
		Role:          RoleUser,
		EmailVerified: true,
		Provider:      provider,
		ProviderID:    providerID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

// HasPassword проверяет, установлен ли пароль.
func (u User) HasPassword() bool {
	return u.PasswordHash != ""
}

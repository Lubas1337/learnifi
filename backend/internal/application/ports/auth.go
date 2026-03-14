package ports

import (
	"time"

	"github.com/google/uuid"
)

// Claims содержит данные из access token.
type Claims struct {
	UserID uuid.UUID
	Role   string
}

// TokenService определяет контракт для генерации и валидации токенов.
type TokenService interface {
	GenerateAccessToken(userID uuid.UUID, role string) (string, time.Duration, error)
	ValidateAccessToken(token string) (*Claims, error)
	GenerateRefreshToken() (plain string, hash string, err error)
	HashRefreshToken(plain string) string
}

// PasswordHasher определяет контракт для хеширования паролей.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) error
}

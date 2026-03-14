package entities

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
)

// TokenType определяет тип верификационного токена.
type TokenType string

const (
	TokenTypeEmailVerification TokenType = "email_verification"
	TokenTypePasswordReset     TokenType = "password_reset"

	verificationTokenBytes = 32
)

// VerificationToken — одноразовый токен для email verification или password reset.
type VerificationToken struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Token     string    `json:"-"`
	Type      TokenType `json:"type"`
	Used      bool      `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// NewVerificationToken создаёт новый верификационный токен.
func NewVerificationToken(userID uuid.UUID, tokenType TokenType, ttl time.Duration) (VerificationToken, error) {
	b := make([]byte, verificationTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return VerificationToken{}, err
	}

	now := time.Now()
	return VerificationToken{
		ID:        uuid.New(),
		UserID:    userID,
		Token:     hex.EncodeToString(b),
		Type:      tokenType,
		ExpiresAt: now.Add(ttl),
		CreatedAt: now,
	}, nil
}

// IsValid проверяет, что токен не использован и не истёк.
func (t VerificationToken) IsValid() bool {
	return !t.Used && time.Now().Before(t.ExpiresAt)
}

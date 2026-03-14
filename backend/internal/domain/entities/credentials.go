package entities

import (
	"unicode/utf8"

	domainerrors "lubax.net/internal/domain/errors"
)

const (
	// MinPasswordLength — минимальная длина пароля (NIST SP 800-63B).
	MinPasswordLength = 8
	// MaxPasswordLength — максимальная длина пароля (защита от DoS при хешировании).
	MaxPasswordLength = 72
	// MaxEmailLength — максимальная длина email.
	MaxEmailLength = 254
)

// Credentials — value object для email + password.
type Credentials struct {
	Email    string
	Password string
}

// NewCredentials валидирует и создаёт Credentials.
func NewCredentials(email, password string) (Credentials, error) {
	if email == "" {
		return Credentials{}, domainerrors.NewDomainError("credentials.new", domainerrors.ErrInvalidInput)
	}
	if utf8.RuneCountInString(email) > MaxEmailLength {
		return Credentials{}, domainerrors.NewDomainError("credentials.new", domainerrors.ErrInvalidInput)
	}
	if err := validatePassword(password); err != nil {
		return Credentials{}, err
	}
	return Credentials{Email: email, Password: password}, nil
}

func validatePassword(password string) error {
	length := utf8.RuneCountInString(password)
	if length < MinPasswordLength {
		return domainerrors.NewDomainError("credentials.password", domainerrors.ErrPasswordTooShort)
	}
	if length > MaxPasswordLength {
		return domainerrors.NewDomainError("credentials.password", domainerrors.ErrPasswordTooLong)
	}
	return nil
}

// TokenPair — пара access + refresh токенов, выдаваемая клиенту.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

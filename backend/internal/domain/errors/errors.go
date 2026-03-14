package errors

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrInvalidInput  = errors.New("invalid input")
	ErrUnauthorized  = errors.New("unauthorized")
	ErrForbidden     = errors.New("forbidden")
	ErrInternal      = errors.New("internal error")

	// Auth-specific errors.
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrPasswordTooShort   = errors.New("password too short")
	ErrPasswordTooLong    = errors.New("password too long")
	ErrTokenExpired       = errors.New("token expired")
	ErrTokenRevoked       = errors.New("token revoked")
	ErrEmailNotVerified   = errors.New("email not verified")

	// Notification-specific errors.
	ErrChannelDisabled    = errors.New("notification channel disabled")
	ErrTemplateNotFound   = errors.New("template not found")
	ErrProviderUnavailable = errors.New("notification provider unavailable")
)

type DomainError struct {
	Op  string
	Err error
}

func NewDomainError(op string, err error) *DomainError {
	return &DomainError{Op: op, Err: err}
}

func (e *DomainError) Error() string {
	return fmt.Sprintf("%s: %s", e.Op, e.Err)
}

func (e *DomainError) Unwrap() error {
	return e.Err
}

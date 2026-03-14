package commands

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
	"lubax.net/internal/domain/repositories"
)

const emailVerificationTTL = 1 * time.Hour

// SendVerificationHandler отправляет email verification токен.
type SendVerificationHandler struct {
	tokens repositories.VerificationTokenRepository
	email  ports.EmailSender
	logger *slog.Logger
}

// NewSendVerificationHandler создаёт handler.
func NewSendVerificationHandler(
	tokens repositories.VerificationTokenRepository,
	email ports.EmailSender,
	logger *slog.Logger,
) *SendVerificationHandler {
	return &SendVerificationHandler{tokens: tokens, email: email, logger: logger}
}

// Handle создаёт verification token и отправляет email.
func (h *SendVerificationHandler) Handle(ctx context.Context, userID uuid.UUID, userEmail string) error {
	vt, err := entities.NewVerificationToken(userID, entities.TokenTypeEmailVerification, emailVerificationTTL)
	if err != nil {
		return fmt.Errorf("send_verification token: %w", err)
	}

	if err := h.tokens.Create(ctx, &vt); err != nil {
		return fmt.Errorf("send_verification create: %w", err)
	}

	if err := h.email.SendVerification(ctx, userEmail, vt.Token); err != nil {
		return fmt.Errorf("send_verification email: %w", err)
	}

	h.logger.Info("verification email sent", "user_id", userID)
	return nil
}

// VerifyEmailHandler обрабатывает подтверждение email.
type VerifyEmailHandler struct {
	tokens repositories.VerificationTokenRepository
	users  repositories.UserRepository
	logger *slog.Logger
}

// NewVerifyEmailHandler создаёт handler.
func NewVerifyEmailHandler(
	tokens repositories.VerificationTokenRepository,
	users repositories.UserRepository,
	logger *slog.Logger,
) *VerifyEmailHandler {
	return &VerifyEmailHandler{tokens: tokens, users: users, logger: logger}
}

// Handle проверяет токен и помечает email как verified.
func (h *VerifyEmailHandler) Handle(ctx context.Context, token string) error {
	vt, err := h.tokens.FindByToken(ctx, token, entities.TokenTypeEmailVerification)
	if err != nil {
		return domainerrors.NewDomainError("verify_email.find", domainerrors.ErrInvalidInput)
	}

	if !vt.IsValid() {
		return domainerrors.NewDomainError("verify_email.expired", domainerrors.ErrTokenExpired)
	}

	user, err := h.users.FindByID(ctx, vt.UserID)
	if err != nil {
		return fmt.Errorf("verify_email find user: %w", err)
	}

	user.EmailVerified = true
	if err := h.users.Update(ctx, user); err != nil {
		return fmt.Errorf("verify_email update user: %w", err)
	}

	if err := h.tokens.MarkUsed(ctx, token); err != nil {
		return fmt.Errorf("verify_email mark_used: %w", err)
	}

	h.logger.Info("email verified", "user_id", vt.UserID)
	return nil
}

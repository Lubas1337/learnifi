package commands

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
	"lubax.net/internal/domain/repositories"
)

const passwordResetTTL = 1 * time.Hour

// ForgotPasswordHandler инициирует процесс сброса пароля.
type ForgotPasswordHandler struct {
	users  repositories.UserRepository
	tokens repositories.VerificationTokenRepository
	email  ports.EmailSender
	logger *slog.Logger
}

// NewForgotPasswordHandler создаёт handler.
func NewForgotPasswordHandler(
	users repositories.UserRepository,
	tokens repositories.VerificationTokenRepository,
	email ports.EmailSender,
	logger *slog.Logger,
) *ForgotPasswordHandler {
	return &ForgotPasswordHandler{users: users, tokens: tokens, email: email, logger: logger}
}

// Handle создаёт reset token и отправляет email.
// Не раскрывает существование аккаунта — всегда возвращает nil.
func (h *ForgotPasswordHandler) Handle(ctx context.Context, emailAddr string) error {
	user, err := h.users.FindByEmail(ctx, emailAddr)
	if err != nil {
		// Не раскрываем существование аккаунта.
		h.logger.Debug("forgot_password: user not found", "email", emailAddr)
		return nil
	}

	vt, err := entities.NewVerificationToken(user.ID, entities.TokenTypePasswordReset, passwordResetTTL)
	if err != nil {
		return fmt.Errorf("forgot_password token: %w", err)
	}

	if err := h.tokens.Create(ctx, &vt); err != nil {
		return fmt.Errorf("forgot_password create: %w", err)
	}

	if err := h.email.SendPasswordReset(ctx, emailAddr, vt.Token); err != nil {
		return fmt.Errorf("forgot_password email: %w", err)
	}

	h.logger.Info("password reset email sent", "user_id", user.ID)
	return nil
}

// ResetPasswordHandler обрабатывает сброс пароля.
type ResetPasswordHandler struct {
	tokens   repositories.VerificationTokenRepository
	users    repositories.UserRepository
	sessions repositories.SessionRepository
	hasher   ports.PasswordHasher
	logger   *slog.Logger
}

// NewResetPasswordHandler создаёт handler.
func NewResetPasswordHandler(
	tokens repositories.VerificationTokenRepository,
	users repositories.UserRepository,
	sessions repositories.SessionRepository,
	hasher ports.PasswordHasher,
	logger *slog.Logger,
) *ResetPasswordHandler {
	return &ResetPasswordHandler{
		tokens: tokens, users: users, sessions: sessions, hasher: hasher, logger: logger,
	}
}

// ResetPasswordInput содержит входные данные для сброса пароля.
type ResetPasswordInput struct {
	Token       string
	NewPassword string
}

// Handle проверяет токен, обновляет пароль и revokes все сессии.
func (h *ResetPasswordHandler) Handle(ctx context.Context, input ResetPasswordInput) error {
	vt, err := h.tokens.FindByToken(ctx, input.Token, entities.TokenTypePasswordReset)
	if err != nil {
		return domainerrors.NewDomainError("reset_password.find", domainerrors.ErrInvalidInput)
	}

	if !vt.IsValid() {
		return domainerrors.NewDomainError("reset_password.expired", domainerrors.ErrTokenExpired)
	}

	hash, err := h.hasher.Hash(input.NewPassword)
	if err != nil {
		return fmt.Errorf("reset_password hash: %w", err)
	}

	user, err := h.users.FindByID(ctx, vt.UserID)
	if err != nil {
		return fmt.Errorf("reset_password find user: %w", err)
	}

	user.PasswordHash = hash
	if err := h.users.Update(ctx, user); err != nil {
		return fmt.Errorf("reset_password update: %w", err)
	}

	// Revoke все сессии после смены пароля.
	if err := h.sessions.RevokeAllByUser(ctx, vt.UserID); err != nil {
		return fmt.Errorf("reset_password revoke sessions: %w", err)
	}

	if err := h.tokens.MarkUsed(ctx, input.Token); err != nil {
		return fmt.Errorf("reset_password mark_used: %w", err)
	}

	h.logger.Info("password reset", "user_id", vt.UserID)
	return nil
}

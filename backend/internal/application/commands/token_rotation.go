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

// IssueTokensHandler создаёт пару токенов и сессию для пользователя.
type IssueTokensHandler struct {
	tokens      ports.TokenService
	sessions    repositories.SessionRepository
	refreshTTL  time.Duration
	logger      *slog.Logger
}

// NewIssueTokensHandler создаёт handler.
func NewIssueTokensHandler(
	tokens ports.TokenService,
	sessions repositories.SessionRepository,
	refreshTTL time.Duration,
	logger *slog.Logger,
) *IssueTokensHandler {
	return &IssueTokensHandler{
		tokens:     tokens,
		sessions:   sessions,
		refreshTTL: refreshTTL,
		logger:     logger,
	}
}

// Handle выдаёт пару access + refresh токенов и создаёт сессию.
func (h *IssueTokensHandler) Handle(ctx context.Context, user *entities.User, deviceInfo string) (*entities.TokenPair, error) {
	accessToken, ttl, err := h.tokens.GenerateAccessToken(user.ID, string(user.Role))
	if err != nil {
		return nil, fmt.Errorf("issue_tokens access: %w", err)
	}

	refreshPlain, refreshHash, err := h.tokens.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("issue_tokens refresh: %w", err)
	}

	session := entities.NewSession(user.ID, refreshHash, deviceInfo, h.refreshTTL)
	if err := h.sessions.Create(ctx, &session); err != nil {
		return nil, fmt.Errorf("issue_tokens session: %w", err)
	}

	h.logger.Info("tokens issued",
		"user_id", user.ID,
		"session_id", session.ID,
	)

	return &entities.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: fmt.Sprintf("%s.%s", session.ID, refreshPlain),
		ExpiresIn:    int(ttl.Seconds()),
	}, nil
}

// RefreshTokensHandler выполняет token rotation с reuse detection.
type RefreshTokensHandler struct {
	tokens     ports.TokenService
	sessions   repositories.SessionRepository
	users      repositories.UserRepository
	refreshTTL time.Duration
	logger     *slog.Logger
}

// NewRefreshTokensHandler создаёт handler.
func NewRefreshTokensHandler(
	tokens ports.TokenService,
	sessions repositories.SessionRepository,
	users repositories.UserRepository,
	refreshTTL time.Duration,
	logger *slog.Logger,
) *RefreshTokensHandler {
	return &RefreshTokensHandler{
		tokens:     tokens,
		sessions:   sessions,
		users:      users,
		refreshTTL: refreshTTL,
		logger:     logger,
	}
}

// RefreshInput содержит входные данные для refresh.
type RefreshInput struct {
	SessionID    uuid.UUID
	RefreshToken string
	DeviceInfo   string
}

// Handle выполняет token rotation.
// Если refresh token уже был использован (reuse) — инвалидирует всю token family.
func (h *RefreshTokensHandler) Handle(ctx context.Context, input RefreshInput) (*entities.TokenPair, error) {
	session, err := h.sessions.FindByID(ctx, input.SessionID)
	if err != nil {
		return nil, domainerrors.NewDomainError("refresh.find_session", domainerrors.ErrUnauthorized)
	}

	// Reuse detection: сессия уже revoked → кража токена.
	if session.Revoked {
		h.logger.Warn("refresh token reuse detected, revoking family",
			"session_id", session.ID,
			"family_id", session.FamilyID,
			"user_id", session.UserID,
		)
		if revokeErr := h.sessions.RevokeByFamily(ctx, session.FamilyID); revokeErr != nil {
			h.logger.Error("CRITICAL: failed to revoke token family after reuse detection",
				"family_id", session.FamilyID,
				"user_id", session.UserID,
				"error", revokeErr,
			)
		}
		return nil, domainerrors.NewDomainError("refresh.reuse_detected", domainerrors.ErrTokenRevoked)
	}

	if session.IsExpired() {
		return nil, domainerrors.NewDomainError("refresh.expired", domainerrors.ErrTokenExpired)
	}

	// Верифицируем hash.
	hash := h.tokens.HashRefreshToken(input.RefreshToken)
	if hash != session.RefreshTokenHash {
		return nil, domainerrors.NewDomainError("refresh.invalid_token", domainerrors.ErrUnauthorized)
	}

	// Revoke текущую сессию (rotation).
	if err := h.sessions.RevokeByID(ctx, session.ID); err != nil {
		return nil, fmt.Errorf("refresh.revoke_old: %w", err)
	}

	// Получаем пользователя для access token claims.
	user, err := h.users.FindByID(ctx, session.UserID)
	if err != nil {
		return nil, fmt.Errorf("refresh.find_user: %w", err)
	}

	// Генерируем новую пару.
	accessToken, ttl, err := h.tokens.GenerateAccessToken(user.ID, string(user.Role))
	if err != nil {
		return nil, fmt.Errorf("refresh.access_token: %w", err)
	}

	refreshPlain, refreshHash, err := h.tokens.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("refresh.refresh_token: %w", err)
	}

	// Создаём новую сессию в той же token family.
	newSession := entities.NewRotatedSession(
		session.UserID, session.FamilyID,
		refreshHash, input.DeviceInfo, h.refreshTTL,
	)
	if err := h.sessions.Create(ctx, &newSession); err != nil {
		return nil, fmt.Errorf("refresh.create_session: %w", err)
	}

	h.logger.Info("tokens refreshed",
		"user_id", user.ID,
		"old_session", session.ID,
		"new_session", newSession.ID,
		"family_id", session.FamilyID,
	)

	return &entities.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: fmt.Sprintf("%s.%s", newSession.ID, refreshPlain),
		ExpiresIn:    int(ttl.Seconds()),
	}, nil
}

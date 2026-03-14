package commands

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
	"lubax.net/internal/domain/repositories"
)

// SocialLoginHandler оркестрирует social login (create/link account + issue tokens).
type SocialLoginHandler struct {
	users       repositories.UserRepository
	issueTokens *IssueTokensHandler
	logger      *slog.Logger
}

// NewSocialLoginHandler создаёт handler.
func NewSocialLoginHandler(
	users repositories.UserRepository,
	issueTokens *IssueTokensHandler,
	logger *slog.Logger,
) *SocialLoginHandler {
	return &SocialLoginHandler{users: users, issueTokens: issueTokens, logger: logger}
}

// Handle обрабатывает social login: создаёт/линкует пользователя и выдаёт токены.
func (h *SocialLoginHandler) Handle(ctx context.Context, info *ports.OAuthUserInfo, deviceInfo string) (*entities.TokenPair, error) {
	user, err := h.users.FindByEmail(ctx, info.Email)
	if err != nil {
		if !isNotFound(err) {
			return nil, fmt.Errorf("social_login find user: %w", err)
		}
		// Пользователь не найден — создаём нового.
		newUser := entities.NewSocialUser(info.Email, info.Provider, info.ProviderID)
		if createErr := h.users.Create(ctx, &newUser); createErr != nil {
			return nil, fmt.Errorf("social_login create: %w", createErr)
		}
		user = &newUser
		h.logger.Info("social user created", "user_id", user.ID, "provider", info.Provider)
	} else {
		h.logger.Info("social user linked", "user_id", user.ID, "provider", info.Provider)
	}

	pair, err := h.issueTokens.Handle(ctx, user, deviceInfo)
	if err != nil {
		return nil, fmt.Errorf("social_login issue tokens: %w", err)
	}

	return pair, nil
}

func isNotFound(err error) bool {
	var de *domainerrors.DomainError
	if errors.As(err, &de) {
		return errors.Is(de.Err, domainerrors.ErrNotFound)
	}
	return errors.Is(err, domainerrors.ErrNotFound)
}

package commands

import (
	"context"
	"fmt"
	"log/slog"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/domain/services"
)

// LoginUserInput содержит входные данные для входа.
type LoginUserInput struct {
	Email      string
	Password   string
	DeviceInfo string
}

// LoginUserHandler оркестрирует вход пользователя.
type LoginUserHandler struct {
	authService *services.AuthService
	issueTokens *IssueTokensHandler
	logger      *slog.Logger
}

// NewLoginUserHandler создаёт handler.
func NewLoginUserHandler(
	authService *services.AuthService,
	issueTokens *IssueTokensHandler,
	logger *slog.Logger,
) *LoginUserHandler {
	return &LoginUserHandler{
		authService: authService,
		issueTokens: issueTokens,
		logger:      logger,
	}
}

// Handle аутентифицирует пользователя и выдаёт пару токенов.
func (h *LoginUserHandler) Handle(ctx context.Context, input LoginUserInput) (*entities.TokenPair, error) {
	user, err := h.authService.Authenticate(ctx, input.Email, input.Password)
	if err != nil {
		return nil, err
	}

	h.logger.Info("user logged in", "user_id", user.ID)

	pair, err := h.issueTokens.Handle(ctx, user, input.DeviceInfo)
	if err != nil {
		return nil, fmt.Errorf("login_user issue tokens: %w", err)
	}

	return pair, nil
}

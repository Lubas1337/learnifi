package commands

import (
	"context"
	"fmt"
	"log/slog"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/domain/services"
)

// RegisterUserInput содержит входные данные для регистрации.
type RegisterUserInput struct {
	Email      string
	Password   string
	DeviceInfo string
}

// RegisterUserHandler оркестрирует регистрацию пользователя.
type RegisterUserHandler struct {
	authService  *services.AuthService
	issueTokens  *IssueTokensHandler
	logger       *slog.Logger
}

// NewRegisterUserHandler создаёт handler.
func NewRegisterUserHandler(
	authService *services.AuthService,
	issueTokens *IssueTokensHandler,
	logger *slog.Logger,
) *RegisterUserHandler {
	return &RegisterUserHandler{
		authService: authService,
		issueTokens: issueTokens,
		logger:      logger,
	}
}

// Handle регистрирует пользователя и выдаёт пару токенов.
func (h *RegisterUserHandler) Handle(ctx context.Context, input RegisterUserInput) (*entities.TokenPair, error) {
	creds, err := entities.NewCredentials(input.Email, input.Password)
	if err != nil {
		return nil, err
	}

	user, err := h.authService.Register(ctx, creds)
	if err != nil {
		return nil, fmt.Errorf("register_user: %w", err)
	}

	h.logger.Info("user registered", "user_id", user.ID, "email", user.Email)

	pair, err := h.issueTokens.Handle(ctx, user, input.DeviceInfo)
	if err != nil {
		return nil, fmt.Errorf("register_user issue tokens: %w", err)
	}

	return pair, nil
}

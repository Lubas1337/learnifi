package ai

import (
	"errors"
	"fmt"
	"log/slog"

	"lubax.net/internal/ai/application/commands"
	"lubax.net/internal/ai/application/ports"
	aihandlers "lubax.net/internal/ai/infrastructure/http/handlers"
	"lubax.net/internal/ai/infrastructure/providers"
	"lubax.net/internal/config"
)

// ErrProviderNotConfigured возвращается если default provider не найден в списке providers.
var ErrProviderNotConfigured = errors.New("provider not found in config")

// Container содержит зависимости AI модуля.
type Container struct {
	Provider    ports.LLMProvider
	ChatHandler *aihandlers.ChatHandler
}

// NewContainer создаёт и связывает компоненты AI модуля.
func NewContainer(cfg config.AIConfig, logger *slog.Logger, registry *providers.Registry) (*Container, error) {
	if registry == nil {
		registry = providers.NewRegistry()
	}

	provider, err := resolveProvider(cfg, registry)
	if err != nil {
		return nil, err
	}

	logger.Info("ai provider initialized", "provider", provider.Name(), "default_model", cfg.DefaultModel)

	sendMessage := commands.NewSendMessageHandler(provider, logger)
	streamMessage := commands.NewStreamMessageHandler(provider, logger)
	chatHandler := aihandlers.NewChatHandler(sendMessage, streamMessage, aihandlers.Defaults{
		Model:       cfg.DefaultModel,
		MaxTokens:   cfg.MaxTokens,
		Temperature: cfg.Temperature,
	})

	return &Container{
		Provider:    provider,
		ChatHandler: chatHandler,
	}, nil
}

func resolveProvider(cfg config.AIConfig, registry *providers.Registry) (ports.LLMProvider, error) {
	for _, pc := range cfg.Providers {
		if pc.Name == cfg.DefaultProvider {
			return registry.Create(pc.Name, providers.ProviderConfig{
				APIKey:  pc.APIKey,
				BaseURL: pc.BaseURL,
				Extra:   pc.Extra,
			})
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrProviderNotConfigured, cfg.DefaultProvider)
}

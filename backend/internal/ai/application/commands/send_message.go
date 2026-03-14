package commands

import (
	"context"
	"fmt"
	"log/slog"

	"lubax.net/internal/ai/application/ports"
	"lubax.net/internal/ai/domain/entities"
)

// SendMessageHandler оркестрирует запрос к LLM провайдеру.
type SendMessageHandler struct {
	provider ports.LLMProvider
	logger   *slog.Logger
}

// NewSendMessageHandler создаёт новый handler.
func NewSendMessageHandler(provider ports.LLMProvider, logger *slog.Logger) *SendMessageHandler {
	return &SendMessageHandler{
		provider: provider,
		logger:   logger,
	}
}

// Handle выполняет запрос к LLM и возвращает результат.
func (h *SendMessageHandler) Handle(ctx context.Context, params entities.CompletionParams) (entities.CompletionResult, error) {
	h.logger.Info("sending completion request",
		"provider", h.provider.Name(),
		"model", params.Model,
		"messages_count", len(params.Messages),
	)

	result, err := h.provider.Complete(ctx, params)
	if err != nil {
		return entities.CompletionResult{}, fmt.Errorf("complete via %s: %w", h.provider.Name(), err)
	}

	h.logger.Info("completion received",
		"provider", h.provider.Name(),
		"model", result.Model,
		"prompt_tokens", result.Usage.PromptTokens,
		"completion_tokens", result.Usage.CompletionTokens,
		"total_tokens", result.Usage.TotalTokens,
	)

	return result, nil
}

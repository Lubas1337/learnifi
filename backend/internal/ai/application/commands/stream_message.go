package commands

import (
	"context"
	"fmt"
	"log/slog"

	"lubax.net/internal/ai/application/ports"
	"lubax.net/internal/ai/domain/entities"
)

// StreamMessageHandler оркестрирует streaming-запрос к LLM провайдеру.
type StreamMessageHandler struct {
	provider ports.LLMProvider
	logger   *slog.Logger
}

// NewStreamMessageHandler создаёт новый handler.
func NewStreamMessageHandler(provider ports.LLMProvider, logger *slog.Logger) *StreamMessageHandler {
	return &StreamMessageHandler{
		provider: provider,
		logger:   logger,
	}
}

// Handle выполняет streaming-запрос к LLM, вызывая onChunk для каждого фрагмента.
func (h *StreamMessageHandler) Handle(ctx context.Context, params entities.CompletionParams, onChunk func(entities.StreamChunk) error) error {
	h.logger.Info("starting streaming request",
		"provider", h.provider.Name(),
		"model", params.Model,
		"messages_count", len(params.Messages),
	)

	err := h.provider.CompleteStream(ctx, params, onChunk)
	if err != nil {
		return fmt.Errorf("stream via %s: %w", h.provider.Name(), err)
	}

	h.logger.Info("streaming finished", "provider", h.provider.Name())

	return nil
}

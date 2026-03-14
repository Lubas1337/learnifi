package ports

import (
	"context"

	"lubax.net/internal/ai/domain/entities"
)

// LLMProvider определяет контракт для взаимодействия с языковыми моделями.
type LLMProvider interface {
	Complete(ctx context.Context, params entities.CompletionParams) (entities.CompletionResult, error)
	CompleteStream(ctx context.Context, params entities.CompletionParams, onChunk func(entities.StreamChunk) error) error
	Name() string
	Capabilities() entities.Capabilities
}

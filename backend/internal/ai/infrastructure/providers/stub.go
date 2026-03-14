package providers

import (
	"context"
	"slices"
	"strings"
	"time"

	"lubax.net/internal/ai/domain/entities"
)

// StubProvider возвращает фиксированный ответ без сетевых вызовов.
type StubProvider struct{}

// NewStubProvider создаёт stub провайдер для разработки и тестирования.
func NewStubProvider() *StubProvider {
	return &StubProvider{}
}

// Complete возвращает фиксированный ответ.
func (p *StubProvider) Complete(_ context.Context, params entities.CompletionParams) (entities.CompletionResult, error) {
	msg := entities.Message{
		Role:    entities.RoleAssistant,
		Content: "This is a stub response. Set AI_PROVIDER=openrouter and provide AI_API_KEY to use a real LLM.",
	}

	if hasImageModality(params.Modalities) {
		msg.Content = "This is a stub image response."
		msg.Images = []entities.ImageData{
			{
				Type:     entities.ContentTypeImageURL,
				ImageURL: entities.ImageURL{URL: "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8/5+hHgAHggJ/PchI7wAAAABJRU5ErkJggg=="},
			},
		}
	}

	return entities.CompletionResult{
		ID:      "stub-completion",
		Message: msg,
		Model:   params.Model,
		Usage:   entities.Usage{},
	}, nil
}

// CompleteStream отправляет streaming-ответ по словам.
func (p *StubProvider) CompleteStream(ctx context.Context, _ entities.CompletionParams, onChunk func(entities.StreamChunk) error) error {
	text := "This is a stub streaming response. Set AI_PROVIDER=openrouter and provide AI_API_KEY to use a real LLM."
	words := strings.Fields(text)

	for i, word := range words {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		content := word
		if i < len(words)-1 {
			content += " "
		}

		chunk := entities.StreamChunk{
			ID:    "stub-stream",
			Model: "stub",
			Delta: entities.Delta{Content: content},
		}

		if i == 0 {
			chunk.Delta.Role = entities.RoleAssistant
		}

		if i == len(words)-1 {
			chunk.FinishReason = "stop"
		}

		if err := onChunk(chunk); err != nil {
			return err
		}

		time.Sleep(50 * time.Millisecond)
	}

	return nil
}

// Name возвращает имя провайдера.
func (p *StubProvider) Name() string {
	return "stub"
}

// Capabilities возвращает возможности stub провайдера.
func (p *StubProvider) Capabilities() entities.Capabilities {
	return entities.Capabilities{
		TextCompletion:  true,
		Streaming:       true,
		ImageGeneration: true,
	}
}

func hasImageModality(modalities []string) bool {
	return slices.Contains(modalities, "image")
}

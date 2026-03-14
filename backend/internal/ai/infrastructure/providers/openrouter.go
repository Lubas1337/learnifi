package providers

import "lubax.net/internal/ai/domain/entities"

// NewOpenRouterProvider создаёт OpenRouter провайдер на базе OpenAI-совместимого API.
func NewOpenRouterProvider(apiKey, baseURL, appTitle string) *OpenAICompatProvider {
	headers := make(map[string]string)
	if appTitle != "" {
		headers["X-Title"] = appTitle
	}

	return NewOpenAICompatProvider(OpenAICompatConfig{
		Name:    "openrouter",
		APIKey:  apiKey,
		BaseURL: baseURL,
		Headers: headers,
		Capabilities: entities.Capabilities{
			TextCompletion:  true,
			Streaming:       true,
			ImageInput:      true,
			ImageGeneration: true,
		},
	})
}

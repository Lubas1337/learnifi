package entities

// CompletionParams содержит параметры запроса к LLM.
type CompletionParams struct {
	Messages    []Message      `json:"messages"`
	Model       string         `json:"model,omitempty"`
	MaxTokens   *int           `json:"max_tokens,omitempty"`
	Temperature *float64       `json:"temperature,omitempty"`
	Stream      bool           `json:"stream,omitempty"`
	Modalities  []string       `json:"modalities,omitempty"`
	ImageConfig *ImageConfig   `json:"image_config,omitempty"`
	Extra       map[string]any `json:"extra,omitempty"`
}

// ImageConfig содержит параметры генерации изображений.
type ImageConfig struct {
	AspectRatio string `json:"aspect_ratio,omitempty"`
	ImageSize   string `json:"image_size,omitempty"`
}

// StreamChunk представляет один фрагмент streaming-ответа.
type StreamChunk struct {
	ID           string
	Model        string
	Delta        Delta
	FinishReason string
	Usage        *Usage
}

// Delta содержит инкрементальное обновление от LLM.
type Delta struct {
	Role    Role
	Content string
	Images  []ImageData
}

// CompletionResult содержит ответ LLM.
type CompletionResult struct {
	ID      string  `json:"id"`
	Message Message `json:"message"`
	Model   string  `json:"model"`
	Usage   Usage   `json:"usage"`
}

// Usage содержит статистику использования токенов.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

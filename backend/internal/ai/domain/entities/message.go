package entities

// Role определяет роль отправителя сообщения в чате.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message представляет одно сообщение в диалоге.
type Message struct {
	Role    Role          `json:"role"`
	Content string        `json:"content"`
	Parts   []ContentPart `json:"parts,omitempty"`
	Images  []ImageData   `json:"images,omitempty"`
}

// HasParts возвращает true если сообщение содержит multimodal контент.
func (m Message) HasParts() bool {
	return len(m.Parts) > 0
}

// ContentType определяет тип контент-блока в multimodal сообщении.
type ContentType string

const (
	ContentTypeText     ContentType = "text"
	ContentTypeImageURL ContentType = "image_url"
)

// ContentPart представляет один блок multimodal контента.
type ContentPart struct {
	Type     ContentType `json:"type"`
	Text     string      `json:"text,omitempty"`
	ImageURL *ImageURL   `json:"image_url,omitempty"`
}

// ImageURL содержит URL изображения (HTTP URL или base64 data URL).
type ImageURL struct {
	URL string `json:"url"`
}

// ImageData представляет сгенерированное изображение в ответе.
type ImageData struct {
	Type     ContentType `json:"type"`
	ImageURL ImageURL    `json:"image_url"`
}

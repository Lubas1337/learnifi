package ports

import (
	"lubax.net/internal/domain/entities"
)

// RenderedContent содержит результат рендеринга шаблона.
type RenderedContent struct {
	Subject string
	HTML    string
	Text    string
}

// TemplateRenderer определяет контракт для рендеринга шаблонов нотификаций.
type TemplateRenderer interface {
	Render(template entities.NotificationTemplate) (RenderedContent, error)
}

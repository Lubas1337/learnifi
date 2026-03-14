package entities

import (
	domainerrors "lubax.net/internal/domain/errors"
)

// NotificationTemplate — value object шаблона нотификации.
type NotificationTemplate struct {
	Name     string            `json:"name"`
	Channel  Channel           `json:"channel"`
	Subject  string            `json:"subject"`
	Body     string            `json:"body"`
	Vars     map[string]string `json:"vars,omitempty"`
}

// NewNotificationTemplate создаёт шаблон нотификации с валидацией.
func NewNotificationTemplate(name string, channel Channel, subject, body string) (NotificationTemplate, error) {
	if name == "" {
		return NotificationTemplate{}, domainerrors.NewDomainError(
			"notification_template.new",
			domainerrors.ErrInvalidInput,
		)
	}
	if body == "" {
		return NotificationTemplate{}, domainerrors.NewDomainError(
			"notification_template.new",
			domainerrors.ErrInvalidInput,
		)
	}
	return NotificationTemplate{
		Name:    name,
		Channel: channel,
		Subject: subject,
		Body:    body,
	}, nil
}

// WithVars возвращает копию шаблона с переменными подстановки.
func (t NotificationTemplate) WithVars(vars map[string]string) NotificationTemplate {
	t.Vars = vars
	return t
}

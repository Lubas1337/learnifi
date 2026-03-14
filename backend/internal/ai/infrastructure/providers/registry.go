package providers

import (
	"errors"
	"fmt"

	"lubax.net/internal/ai/application/ports"
)

// ErrProviderNotRegistered возвращается при попытке создать незарегистрированный провайдер.
var ErrProviderNotRegistered = errors.New("provider not registered")

// ProviderFactory создаёт LLM провайдер из конфигурации.
type ProviderFactory func(cfg ProviderConfig) (ports.LLMProvider, error)

// ProviderConfig содержит параметры для создания провайдера.
type ProviderConfig struct {
	APIKey  string
	BaseURL string
	Extra   map[string]string
}

// Registry хранит фабрики провайдеров и создаёт провайдеры по имени.
type Registry struct {
	factories map[string]ProviderFactory
}

// NewRegistry создаёт Registry с предзарегистрированными провайдерами.
func NewRegistry() *Registry {
	r := &Registry{
		factories: make(map[string]ProviderFactory),
	}

	r.Register("openrouter", func(cfg ProviderConfig) (ports.LLMProvider, error) {
		if cfg.APIKey == "" {
			return nil, ErrAPIKeyRequired
		}
		return NewOpenRouterProvider(cfg.APIKey, cfg.BaseURL, cfg.Extra["app_title"]), nil
	})

	r.Register("stub", func(_ ProviderConfig) (ports.LLMProvider, error) {
		return NewStubProvider(), nil
	})

	return r
}

// Register регистрирует фабрику провайдера. Перезаписывает существующую.
func (r *Registry) Register(name string, factory ProviderFactory) {
	r.factories[name] = factory
}

// Create создаёт провайдер по имени и конфигурации.
func (r *Registry) Create(name string, cfg ProviderConfig) (ports.LLMProvider, error) {
	factory, ok := r.factories[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrProviderNotRegistered, name)
	}
	return factory(cfg)
}

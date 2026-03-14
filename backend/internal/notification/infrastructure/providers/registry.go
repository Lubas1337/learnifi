package providers

import (
	"errors"
	"fmt"

	"lubax.net/internal/application/ports"
)

// ErrProviderNotRegistered возвращается при попытке создать незарегистрированный провайдер.
var ErrProviderNotRegistered = errors.New("provider not registered")

// SenderFactory создаёт NotificationSender из конфигурации провайдера.
type SenderFactory func(cfg ProviderConfig) (ports.NotificationSender, error)

// ProviderConfig содержит параметры для создания провайдера нотификаций.
type ProviderConfig struct {
	APIKey    string
	FromEmail string
	FromName  string
	Extra     map[string]string
}

// SenderRegistry хранит фабрики провайдеров нотификаций и создаёт их по имени.
type SenderRegistry struct {
	factories map[string]SenderFactory
}

// NewSenderRegistry создаёт SenderRegistry с предзарегистрированным log-провайдером.
func NewSenderRegistry() *SenderRegistry {
	r := &SenderRegistry{
		factories: make(map[string]SenderFactory),
	}

	r.Register("log", func(cfg ProviderConfig) (ports.NotificationSender, error) {
		return NewLogSender(cfg.FromEmail), nil
	})

	r.Register("resend", func(cfg ProviderConfig) (ports.NotificationSender, error) {
		if cfg.APIKey == "" {
			return nil, ErrAPIKeyRequired
		}
		return NewResendSender(cfg.APIKey, cfg.FromEmail, cfg.FromName), nil
	})

	r.Register("apns", func(cfg ProviderConfig) (ports.NotificationSender, error) {
		keyPath := cfg.Extra["key_path"]
		if keyPath == "" {
			return nil, ErrAPNsKeyRequired
		}
		keyID := cfg.Extra["key_id"]
		teamID := cfg.Extra["team_id"]
		bundleID := cfg.Extra["bundle_id"]
		production := cfg.Extra["production"] == "true"
		return NewAPNsSender(keyPath, keyID, teamID, bundleID, production)
	})

	return r
}

// Register регистрирует фабрику провайдера. Перезаписывает существующую.
func (r *SenderRegistry) Register(name string, factory SenderFactory) {
	r.factories[name] = factory
}

// Create создаёт провайдер нотификаций по имени и конфигурации.
func (r *SenderRegistry) Create(name string, cfg ProviderConfig) (ports.NotificationSender, error) {
	factory, ok := r.factories[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrProviderNotRegistered, name)
	}
	return factory(cfg)
}

package notification

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go/jetstream"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/config"
	"lubax.net/internal/domain/entities"
	"lubax.net/internal/notification/application/commands"
	"lubax.net/internal/notification/application/queries"
	notifhandlers "lubax.net/internal/notification/infrastructure/http/handlers"
	"lubax.net/internal/notification/infrastructure/messaging"
	notifpersistence "lubax.net/internal/notification/infrastructure/persistence"
	"lubax.net/internal/notification/infrastructure/providers"
	"lubax.net/internal/notification/infrastructure/templates"
)

// ErrProviderNotConfigured возвращается если default provider не найден.
var ErrProviderNotConfigured = errors.New("notification provider not found in config")

// Container содержит зависимости notification модуля.
type Container struct {
	Sender              ports.NotificationSender
	NotificationHandler *notifhandlers.NotificationHandler
	WebhookHandler      *notifhandlers.WebhookHandler
	DeviceHandler       *notifhandlers.DeviceHandler
	Consumer            *messaging.Consumer
	Publisher           *messaging.Publisher
	SendHandler         *commands.SendNotificationHandler
}

// NewContainer создаёт и связывает компоненты notification модуля.
func NewContainer(
	cfg config.NotificationConfig,
	pool *pgxpool.Pool,
	js jetstream.JetStream,
	logger *slog.Logger,
) (*Container, error) {
	// Registry + provider
	registry := providers.NewSenderRegistry()

	sender, err := resolveProvider(cfg, registry)
	if err != nil {
		return nil, err
	}

	logger.Info("notification provider initialized",
		"provider", cfg.DefaultProvider,
		"from_email", cfg.FromEmail,
	)

	// Repositories
	notifRepo := notifpersistence.NewNotificationPostgres(pool)
	prefRepo := notifpersistence.NewPreferencePostgres(pool)
	deviceRepo := notifpersistence.NewDeviceTokenPostgres(pool)

	// Template renderer
	renderer, err := templates.NewHTMLRenderer(cfg.FromName)
	if err != nil {
		return nil, fmt.Errorf("init template renderer: %w", err)
	}

	// Commands
	sendHandler := commands.NewSendNotificationHandler(notifRepo, prefRepo, renderer, logger)
	markReadHandler := commands.NewMarkReadHandler(notifRepo, logger)
	updatePrefsHandler := commands.NewUpdatePreferencesHandler(prefRepo, logger)

	// Queries
	listHandler := queries.NewListNotificationsHandler(notifRepo)
	getPrefsHandler := queries.NewGetPreferencesHandler(prefRepo)
	countUnreadHandler := queries.NewCountUnreadHandler(notifRepo)

	// HTTP handlers
	notifHandler := notifhandlers.NewNotificationHandler(
		sendHandler, markReadHandler, updatePrefsHandler,
		listHandler, getPrefsHandler, countUnreadHandler,
		logger,
	)
	webhookHandler := notifhandlers.NewWebhookHandler(notifRepo, cfg.WebhookSecret, logger)
	deviceHandler := notifhandlers.NewDeviceHandler(deviceRepo, logger)

	// Messaging
	publisher := messaging.NewPublisher(js)
	senders := map[entities.Channel]ports.NotificationSender{
		sender.Channel(): sender,
	}
	consumer := messaging.NewConsumer(js, senders, notifRepo, deviceRepo, logger)

	return &Container{
		Sender:              sender,
		NotificationHandler: notifHandler,
		WebhookHandler:      webhookHandler,
		DeviceHandler:       deviceHandler,
		Consumer:            consumer,
		Publisher:           publisher,
		SendHandler:         sendHandler,
	}, nil
}

func resolveProvider(cfg config.NotificationConfig, registry *providers.SenderRegistry) (ports.NotificationSender, error) {
	for _, pc := range cfg.Providers {
		if pc.Name == cfg.DefaultProvider {
			return registry.Create(pc.Name, providers.ProviderConfig{
				APIKey:    pc.APIKey,
				FromEmail: cfg.FromEmail,
				FromName:  cfg.FromName,
				Extra:     pc.Extra,
			})
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrProviderNotConfigured, cfg.DefaultProvider)
}

package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
	"lubax.net/internal/domain/repositories"
	"lubax.net/internal/notification/infrastructure/providers"
)

// Consumer processes notification send events from NATS JetStream.
type Consumer struct {
	js         jetstream.JetStream
	senders    map[entities.Channel]ports.NotificationSender
	notifRepo  repositories.NotificationRepository
	deviceRepo repositories.DeviceTokenRepository
	logger     *slog.Logger
	cancel     context.CancelFunc
}

// NewConsumer creates a Consumer with multi-channel dispatch support.
func NewConsumer(
	js jetstream.JetStream,
	senders map[entities.Channel]ports.NotificationSender,
	notifRepo repositories.NotificationRepository,
	deviceRepo repositories.DeviceTokenRepository,
	logger *slog.Logger,
) *Consumer {
	return &Consumer{
		js:         js,
		senders:    senders,
		notifRepo:  notifRepo,
		deviceRepo: deviceRepo,
		logger:     logger,
	}
}

// Start begins consuming notification events. Call Stop() for graceful shutdown.
func (c *Consumer) Start(ctx context.Context) error {
	stream, err := EnsureStream(ctx, c.js)
	if err != nil {
		return fmt.Errorf("consumer start: %w", err)
	}

	cons, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Durable:       ConsumerName,
		AckWait:       30 * time.Second,
		MaxDeliver:    MaxDeliverAttempts,
		BackOff:       []time.Duration{1 * time.Second, 5 * time.Second, 30 * time.Second, 2 * time.Minute, 10 * time.Minute},
		FilterSubject: SubjectSend,
	})
	if err != nil {
		return fmt.Errorf("consumer start: create consumer: %w", err)
	}

	ctx, cancel := context.WithCancel(ctx)
	c.cancel = cancel

	subscription, err := cons.Consume(func(msg jetstream.Msg) {
		c.handleMessage(ctx, msg)
	})
	if err != nil {
		cancel()
		return fmt.Errorf("consumer start: consume: %w", err)
	}

	go func() {
		<-ctx.Done()
		subscription.Stop()
	}()

	c.logger.Info("notification consumer started", "stream", StreamName, "consumer", ConsumerName)
	return nil
}

// Stop gracefully stops the consumer.
func (c *Consumer) Stop() {
	if c.cancel != nil {
		c.cancel()
	}
}

func (c *Consumer) handleMessage(ctx context.Context, msg jetstream.Msg) {
	var event NotificationEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		c.logger.Error("consumer: unmarshal event failed", "error", err)
		_ = msg.Term()
		return
	}

	c.logger.Info("consumer: processing notification", "notification_id", event.NotificationID)

	notification, err := c.notifRepo.FindByID(ctx, event.NotificationID)
	if err != nil {
		c.logger.Error("consumer: find notification failed",
			"notification_id", event.NotificationID,
			"error", err,
		)
		_ = msg.Nak()
		return
	}

	if notification.IsTerminal() {
		c.logger.Debug("consumer: notification already terminal",
			"notification_id", event.NotificationID,
			"status", notification.Status,
		)
		_ = msg.Ack()
		return
	}

	sender, ok := c.senders[notification.Channel]
	if !ok {
		c.logger.Error("consumer: no sender for channel", "channel", notification.Channel)
		_ = msg.Term()
		return
	}

	queued := notification.MarkQueued()
	if err := c.notifRepo.Update(ctx, &queued); err != nil {
		c.logger.Error("consumer: mark queued failed", "error", err)
		_ = msg.Nak()
		return
	}

	switch notification.Channel {
	case entities.ChannelPush:
		c.dispatchPush(ctx, &queued, sender, msg)
	default:
		c.dispatchSingle(ctx, &queued, sender, msg)
	}
}

// dispatchPush fans out a push notification to all user's registered devices.
func (c *Consumer) dispatchPush(ctx context.Context, notification *entities.Notification, sender ports.NotificationSender, msg jetstream.Msg) {
	devices, err := c.deviceRepo.FindByUserID(ctx, notification.UserID)
	if err != nil {
		c.logger.Error("consumer: find devices failed", "error", err)
		_ = msg.Nak()
		return
	}

	if len(devices) == 0 {
		c.logger.Warn("consumer: no devices for user", "user_id", notification.UserID)
		failed := notification.MarkFailed("no devices registered")
		_ = c.notifRepo.Update(ctx, &failed)
		_ = msg.Ack()
		return
	}

	var lastRef string
	var sendErrors int
	for _, device := range devices {
		meta := make(map[string]string)
		for k, v := range notification.Metadata {
			meta[k] = v
		}
		meta["device_token"] = device.Token

		deviceNotif := notification.WithMetadata(meta)

		result, err := sender.Send(ctx, &deviceNotif)
		if err != nil {
			if errors.Is(err, providers.ErrDeviceTokenInvalid) {
				c.logger.Info("consumer: deleting invalid device token",
					"token", device.Token,
				)
				_ = c.deviceRepo.DeleteByToken(ctx, device.Token)
			} else {
				c.logger.Error("consumer: push failed",
					"device_token", device.Token,
					"error", err,
				)
			}
			sendErrors++
			continue
		}
		lastRef = result.ProviderRef
	}

	if sendErrors == len(devices) {
		failed := notification.MarkFailed("all devices failed")
		_ = c.notifRepo.Update(ctx, &failed)
	} else {
		sent := notification.MarkSent(lastRef)
		_ = c.notifRepo.Update(ctx, &sent)
	}
	_ = msg.Ack()
}

// dispatchSingle sends a notification through a single sender (email, in-app, etc.).
func (c *Consumer) dispatchSingle(ctx context.Context, notification *entities.Notification, sender ports.NotificationSender, msg jetstream.Msg) {
	result, err := sender.Send(ctx, notification)
	if err != nil {
		c.logger.Error("consumer: send failed", "error", err)
		failed := notification.MarkFailed(err.Error())
		_ = c.notifRepo.Update(ctx, &failed)
		_ = msg.NakWithDelay(5 * time.Second)
		return
	}

	sent := notification.MarkSent(result.ProviderRef)
	_ = c.notifRepo.Update(ctx, &sent)
	_ = msg.Ack()
	c.logger.Info("consumer: notification sent",
		"notification_id", notification.ID,
		"provider_ref", result.ProviderRef,
	)
}

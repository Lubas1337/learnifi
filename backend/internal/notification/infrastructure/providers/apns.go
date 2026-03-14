package providers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/sideshow/apns2"
	"github.com/sideshow/apns2/payload"
	"github.com/sideshow/apns2/token"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
)

// ErrDeviceTokenInvalid is returned when APNs reports the device token as invalid (410 Gone).
// The consumer should delete this token from the database.
var ErrDeviceTokenInvalid = errors.New("device token invalid")

// ErrAPNsKeyRequired is returned when APNs key path is not provided.
var ErrAPNsKeyRequired = errors.New("apns key path required")

// APNsSender implements NotificationSender for iOS push notifications via APNs.
type APNsSender struct {
	client   *apns2.Client
	bundleID string
	logger   *slog.Logger
}

// NewAPNsSender creates an APNsSender with JWT token-based auth.
func NewAPNsSender(keyPath, keyID, teamID, bundleID string, production bool) (*APNsSender, error) {
	authKey, err := token.AuthKeyFromFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("apns: load auth key: %w", err)
	}

	tok := &token.Token{
		AuthKey: authKey,
		KeyID:   keyID,
		TeamID:  teamID,
	}

	client := apns2.NewTokenClient(tok)
	if production {
		client = client.Production()
	} else {
		client = client.Development()
	}

	return &APNsSender{
		client:   client,
		bundleID: bundleID,
		logger:   slog.Default(),
	}, nil
}

// Send отправляет push-нотификацию через APNs.
func (s *APNsSender) Send(ctx context.Context, notification *entities.Notification) (ports.SendResult, error) {
	deviceToken := notification.Metadata["device_token"]
	if deviceToken == "" {
		return ports.SendResult{}, domainerrors.NewDomainError(
			"apns.send",
			domainerrors.ErrInvalidInput,
		)
	}

	p := payload.NewPayload().
		AlertTitle(notification.Subject).
		AlertBody(notification.Body).
		Sound("default").
		Badge(1)

	if category, ok := notification.Metadata["category"]; ok {
		p = p.Category(category)
	}
	if threadID, ok := notification.Metadata["thread_id"]; ok {
		p = p.ThreadID(threadID)
	}

	apnsNotification := &apns2.Notification{
		DeviceToken: deviceToken,
		Topic:       s.bundleID,
		Payload:     p,
		PushType:    apns2.PushTypeAlert,
		Priority:    apns2.PriorityHigh,
	}

	res, err := s.client.PushWithContext(ctx, apnsNotification)
	if err != nil {
		s.logger.Error("apns: push failed",
			"notification_id", notification.ID,
			"error", err,
		)
		return ports.SendResult{}, domainerrors.NewDomainError(
			"apns.send",
			domainerrors.ErrProviderUnavailable,
		)
	}

	if res.StatusCode == 410 || res.Reason == apns2.ReasonUnregistered || res.Reason == apns2.ReasonExpiredToken {
		s.logger.Warn("apns: device token invalid",
			"device_token", deviceToken,
			"reason", res.Reason,
		)
		return ports.SendResult{}, fmt.Errorf("%w: %s", ErrDeviceTokenInvalid, deviceToken)
	}

	if res.StatusCode == 400 && res.Reason == apns2.ReasonBadDeviceToken {
		s.logger.Warn("apns: bad device token",
			"device_token", deviceToken,
			"reason", res.Reason,
		)
		return ports.SendResult{}, fmt.Errorf("%w: %s", ErrDeviceTokenInvalid, deviceToken)
	}

	if !res.Sent() {
		s.logger.Error("apns: push rejected",
			"notification_id", notification.ID,
			"status", res.StatusCode,
			"reason", res.Reason,
		)
		return ports.SendResult{}, domainerrors.NewDomainError(
			"apns.send",
			domainerrors.ErrProviderUnavailable,
		)
	}

	s.logger.Info("apns: sent",
		"notification_id", notification.ID,
		"apns_id", res.ApnsID,
	)

	return ports.SendResult{ProviderRef: res.ApnsID}, nil
}

// Channel возвращает канал доставки (push).
func (s *APNsSender) Channel() entities.Channel {
	return entities.ChannelPush
}

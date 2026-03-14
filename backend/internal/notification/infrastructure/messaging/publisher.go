package messaging

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"
)

// NotificationEvent is published to NATS when a notification needs to be sent.
type NotificationEvent struct {
	NotificationID uuid.UUID `json:"notification_id"`
}

// Publisher publishes notification events to NATS JetStream.
type Publisher struct {
	js jetstream.JetStream
}

// NewPublisher creates a Publisher.
func NewPublisher(js jetstream.JetStream) *Publisher {
	return &Publisher{js: js}
}

// PublishSend publishes a send notification event.
func (p *Publisher) PublishSend(ctx context.Context, notificationID uuid.UUID) error {
	event := NotificationEvent{NotificationID: notificationID}
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("publish send: marshal: %w", err)
	}

	_, err = p.js.Publish(ctx, SubjectSend, data)
	if err != nil {
		return fmt.Errorf("publish send: %w", err)
	}
	return nil
}

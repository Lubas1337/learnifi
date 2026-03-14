package messaging

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"
)

const (
	StreamName         = "NOTIFICATIONS"
	SubjectSend        = "notifications.send"
	SubjectStatus      = "notifications.status"
	ConsumerName       = "notification-worker"
	MaxDeliverAttempts = 5
)

// EnsureStream creates or updates the NOTIFICATIONS JetStream stream.
func EnsureStream(ctx context.Context, js jetstream.JetStream) (jetstream.Stream, error) {
	stream, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:      StreamName,
		Subjects:  []string{SubjectSend, SubjectStatus + ".>"},
		Retention: jetstream.WorkQueuePolicy,
		MaxAge:    7 * 24 * time.Hour,
		Storage:   jetstream.FileStorage,
	})
	if err != nil {
		return nil, fmt.Errorf("ensure stream: %w", err)
	}
	return stream, nil
}

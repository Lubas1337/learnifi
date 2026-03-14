package providers

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
)

func TestResendSender_Channel(t *testing.T) {
	sender := NewResendSender("re_test_key", "test@example.com", "Test")

	if got := sender.Channel(); got != entities.ChannelEmail {
		t.Errorf("Channel() = %q, want %q", got, entities.ChannelEmail)
	}
}

func TestResendSender_Send_EmptyTo(t *testing.T) {
	sender := NewResendSender("re_test_key", "test@example.com", "Test")

	tests := []struct {
		name     string
		metadata map[string]string
	}{
		{
			name:     "nil metadata",
			metadata: nil,
		},
		{
			name:     "empty metadata",
			metadata: map[string]string{},
		},
		{
			name:     "metadata without to",
			metadata: map[string]string{"text": "plain text"},
		},
		{
			name:     "empty to value",
			metadata: map[string]string{"to": ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notif := entities.NewNotification(
				uuid.New(),
				entities.ChannelEmail,
				entities.TypeTransactional,
				"Test Subject",
				"<p>Test Body</p>",
			)
			if tt.metadata != nil {
				notif = notif.WithMetadata(tt.metadata)
			}

			_, err := sender.Send(context.Background(), &notif)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !errors.Is(err, domainerrors.ErrInvalidInput) {
				t.Errorf("err = %v, want %v", err, domainerrors.ErrInvalidInput)
			}
		})
	}
}

func TestResendFactory_EmptyAPIKey(t *testing.T) {
	r := NewSenderRegistry()

	_, err := r.Create("resend", ProviderConfig{
		FromEmail: "test@example.com",
		FromName:  "Test",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrAPIKeyRequired) {
		t.Errorf("err = %v, want %v", err, ErrAPIKeyRequired)
	}
}

func TestResendFactory_ValidAPIKey(t *testing.T) {
	r := NewSenderRegistry()

	sender, err := r.Create("resend", ProviderConfig{
		APIKey:    "re_test_123",
		FromEmail: "test@example.com",
		FromName:  "Test Sender",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sender == nil {
		t.Fatal("sender is nil")
	}
	if got := sender.Channel(); got != entities.ChannelEmail {
		t.Errorf("Channel() = %q, want %q", got, entities.ChannelEmail)
	}
}

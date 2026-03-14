package providers

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
)

func TestSenderRegistry_Create(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		cfg      ProviderConfig
		wantErr  error
	}{
		{
			name:     "registered log provider",
			provider: "log",
			cfg:      ProviderConfig{FromEmail: "test@example.com"},
		},
		{
			name:     "unregistered provider",
			provider: "unknown",
			wantErr:  ErrProviderNotRegistered,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewSenderRegistry()

			sender, err := r.Create(tt.provider, tt.cfg)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if sender == nil {
				t.Fatal("sender is nil")
			}
		})
	}
}

func TestSenderRegistry_RegisterCustom(t *testing.T) {
	r := NewSenderRegistry()

	r.Register("custom", func(_ ProviderConfig) (ports.NotificationSender, error) {
		return NewLogSender("custom@example.com"), nil
	})

	sender, err := r.Create("custom", ProviderConfig{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sender == nil {
		t.Fatal("sender is nil")
	}
}

var errOverwritten = errors.New("overwritten factory")

func TestSenderRegistry_RegisterOverwrite(t *testing.T) {
	r := NewSenderRegistry()

	r.Register("log", func(_ ProviderConfig) (ports.NotificationSender, error) {
		return nil, errOverwritten
	})

	_, err := r.Create("log", ProviderConfig{})
	if !errors.Is(err, errOverwritten) {
		t.Fatalf("expected errOverwritten, got: %v", err)
	}
}

func TestLogSender_Send(t *testing.T) {
	sender := NewLogSender("test@example.com")

	notif := entities.NewNotification(
		uuid.New(),
		entities.ChannelEmail,
		entities.TypeTransactional,
		"Test Subject",
		"Test Body",
	)

	result, err := sender.Send(context.Background(), &notif)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantPrefix := "log-"
	if len(result.ProviderRef) <= len(wantPrefix) {
		t.Fatalf("ProviderRef = %q, want prefix %q", result.ProviderRef, wantPrefix)
	}
	if result.ProviderRef[:len(wantPrefix)] != wantPrefix {
		t.Errorf("ProviderRef = %q, want prefix %q", result.ProviderRef, wantPrefix)
	}
}

func TestLogSender_Channel(t *testing.T) {
	sender := NewLogSender("test@example.com")

	if got := sender.Channel(); got != entities.ChannelEmail {
		t.Errorf("Channel() = %q, want %q", got, entities.ChannelEmail)
	}
}

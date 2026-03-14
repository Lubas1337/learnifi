package providers

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
)

func TestAPNsSender_Channel(t *testing.T) {
	sender := &APNsSender{bundleID: "com.example.app"}

	if got := sender.Channel(); got != entities.ChannelPush {
		t.Errorf("Channel() = %q, want %q", got, entities.ChannelPush)
	}
}

func TestAPNsSender_Send_EmptyDeviceToken(t *testing.T) {
	sender := &APNsSender{bundleID: "com.example.app"}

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
			name:     "metadata without device_token",
			metadata: map[string]string{"category": "chat"},
		},
		{
			name:     "empty device_token value",
			metadata: map[string]string{"device_token": ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notif := entities.NewNotification(
				uuid.New(),
				entities.ChannelPush,
				entities.TypeTransactional,
				"Test Title",
				"Test Body",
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

func TestAPNsFactory_MissingKeyPath(t *testing.T) {
	r := NewSenderRegistry()

	tests := []struct {
		name  string
		extra map[string]string
	}{
		{
			name:  "nil extra",
			extra: nil,
		},
		{
			name:  "empty extra",
			extra: map[string]string{},
		},
		{
			name:  "empty key_path value",
			extra: map[string]string{"key_path": ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := r.Create("apns", ProviderConfig{Extra: tt.extra})
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !errors.Is(err, ErrAPNsKeyRequired) {
				t.Errorf("err = %v, want %v", err, ErrAPNsKeyRequired)
			}
		})
	}
}

func TestErrDeviceTokenInvalid_Is(t *testing.T) {
	wrapped := errors.New("device token invalid")
	if errors.Is(wrapped, ErrDeviceTokenInvalid) {
		t.Fatal("unrelated error should not match ErrDeviceTokenInvalid")
	}

	sentinel := ErrDeviceTokenInvalid
	if !errors.Is(sentinel, ErrDeviceTokenInvalid) {
		t.Fatal("sentinel should match ErrDeviceTokenInvalid")
	}

	wrappedSentinel := errors.Join(ErrDeviceTokenInvalid, errors.New("extra context"))
	if !errors.Is(wrappedSentinel, ErrDeviceTokenInvalid) {
		t.Fatal("joined error should match ErrDeviceTokenInvalid")
	}
}

package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/notification/infrastructure/http/handlers"
)

type mockNotificationRepo struct {
	findByProviderRefFn func(ctx context.Context, providerRef string) (*entities.Notification, error)
	updateFn            func(ctx context.Context, notification *entities.Notification) error

	updatedNotification *entities.Notification
}

func (m *mockNotificationRepo) FindByID(_ context.Context, _ uuid.UUID) (*entities.Notification, error) {
	return nil, nil
}

func (m *mockNotificationRepo) FindByProviderRef(ctx context.Context, providerRef string) (*entities.Notification, error) {
	if m.findByProviderRefFn != nil {
		return m.findByProviderRefFn(ctx, providerRef)
	}
	return nil, nil
}

func (m *mockNotificationRepo) FindByUserID(_ context.Context, _ uuid.UUID, _, _ int) ([]*entities.Notification, error) {
	return nil, nil
}

func (m *mockNotificationRepo) CountByUserID(_ context.Context, _ uuid.UUID) (int64, error) {
	return 0, nil
}

func (m *mockNotificationRepo) Create(_ context.Context, _ *entities.Notification) error {
	return nil
}

func (m *mockNotificationRepo) Update(ctx context.Context, notification *entities.Notification) error {
	m.updatedNotification = notification
	if m.updateFn != nil {
		return m.updateFn(ctx, notification)
	}
	return nil
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func newSentNotification(providerRef string) *entities.Notification {
	now := time.Now()
	return &entities.Notification{
		ID:          uuid.New(),
		UserID:      uuid.New(),
		Channel:     entities.ChannelEmail,
		Type:        entities.TypeTransactional,
		Status:      entities.StatusSent,
		Subject:     "Test",
		Body:        "Test body",
		ProviderRef: providerRef,
		SentAt:      &now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func makeWebhookBody(t *testing.T, eventType string, data any) []byte {
	t.Helper()
	dataBytes, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal data: %v", err)
	}
	body, err := json.Marshal(map[string]any{
		"type": eventType,
		"data": json.RawMessage(dataBytes),
	})
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	return body
}

func TestHandleResendWebhook(t *testing.T) {
	emailID := "re_" + uuid.New().String()

	tests := []struct {
		name               string
		webhookSecret      string
		headers            map[string]string
		body               []byte
		setupRepo          func(*mockNotificationRepo)
		wantStatus         int
		wantUpdatedStatus  entities.NotificationStatus
		wantNoUpdate       bool
	}{
		{
			name:          "email.delivered updates status",
			webhookSecret: "",
			body: makeWebhookBody(t, "email.delivered", map[string]string{
				"email_id": emailID,
			}),
			setupRepo: func(m *mockNotificationRepo) {
				n := newSentNotification(emailID)
				m.findByProviderRefFn = func(_ context.Context, ref string) (*entities.Notification, error) {
					if ref == emailID {
						return n, nil
					}
					return nil, nil
				}
			},
			wantStatus:        http.StatusOK,
			wantUpdatedStatus: entities.StatusDelivered,
		},
		{
			name:          "email.sent updates status",
			webhookSecret: "",
			body: makeWebhookBody(t, "email.sent", map[string]string{
				"email_id": emailID,
			}),
			setupRepo: func(m *mockNotificationRepo) {
				n := newSentNotification(emailID)
				n.Status = entities.StatusQueued
				m.findByProviderRefFn = func(_ context.Context, ref string) (*entities.Notification, error) {
					if ref == emailID {
						return n, nil
					}
					return nil, nil
				}
			},
			wantStatus:        http.StatusOK,
			wantUpdatedStatus: entities.StatusSent,
		},
		{
			name:          "email.bounced updates status to failed",
			webhookSecret: "",
			body: makeWebhookBody(t, "email.bounced", map[string]any{
				"email_id": emailID,
				"message":  "mailbox full",
			}),
			setupRepo: func(m *mockNotificationRepo) {
				n := newSentNotification(emailID)
				m.findByProviderRefFn = func(_ context.Context, ref string) (*entities.Notification, error) {
					if ref == emailID {
						return n, nil
					}
					return nil, nil
				}
			},
			wantStatus:        http.StatusOK,
			wantUpdatedStatus: entities.StatusFailed,
		},
		{
			name:          "unknown event type returns 200",
			webhookSecret: "",
			body: makeWebhookBody(t, "email.unknown_event", map[string]string{
				"email_id": emailID,
			}),
			setupRepo:    func(_ *mockNotificationRepo) {},
			wantStatus:   http.StatusOK,
			wantNoUpdate: true,
		},
		{
			name:          "invalid JSON body returns 400",
			webhookSecret: "",
			body:          []byte(`{invalid json`),
			setupRepo:     func(_ *mockNotificationRepo) {},
			wantStatus:    http.StatusBadRequest,
			wantNoUpdate:  true,
		},
		{
			name:          "missing svix headers when secret configured returns 401",
			webhookSecret: "whsec_test_secret",
			headers:       map[string]string{},
			body: makeWebhookBody(t, "email.delivered", map[string]string{
				"email_id": emailID,
			}),
			setupRepo:    func(_ *mockNotificationRepo) {},
			wantStatus:   http.StatusUnauthorized,
			wantNoUpdate: true,
		},
		{
			name:          "svix headers present when secret configured proceeds",
			webhookSecret: "whsec_test_secret",
			headers: map[string]string{
				"svix-id":        "msg_test123",
				"svix-timestamp": "1234567890",
				"svix-signature": "v1,test_sig",
			},
			body: makeWebhookBody(t, "email.delivered", map[string]string{
				"email_id": emailID,
			}),
			setupRepo: func(m *mockNotificationRepo) {
				n := newSentNotification(emailID)
				m.findByProviderRefFn = func(_ context.Context, ref string) (*entities.Notification, error) {
					if ref == emailID {
						return n, nil
					}
					return nil, nil
				}
			},
			wantStatus:        http.StatusOK,
			wantUpdatedStatus: entities.StatusDelivered,
		},
		{
			name:          "terminal notification is not updated",
			webhookSecret: "",
			body: makeWebhookBody(t, "email.delivered", map[string]string{
				"email_id": emailID,
			}),
			setupRepo: func(m *mockNotificationRepo) {
				n := newSentNotification(emailID)
				failed := n.MarkFailed("already failed")
				m.findByProviderRefFn = func(_ context.Context, ref string) (*entities.Notification, error) {
					if ref == emailID {
						return &failed, nil
					}
					return nil, nil
				}
			},
			wantStatus:   http.StatusOK,
			wantNoUpdate: true,
		},
		{
			name:          "notification not found returns 200",
			webhookSecret: "",
			body: makeWebhookBody(t, "email.delivered", map[string]string{
				"email_id": "re_nonexistent",
			}),
			setupRepo: func(m *mockNotificationRepo) {
				m.findByProviderRefFn = func(_ context.Context, _ string) (*entities.Notification, error) {
					return nil, nil
				}
			},
			wantStatus:   http.StatusOK,
			wantNoUpdate: true,
		},
		{
			name:          "email.complained updates status to failed",
			webhookSecret: "",
			body: makeWebhookBody(t, "email.complained", map[string]string{
				"email_id": emailID,
			}),
			setupRepo: func(m *mockNotificationRepo) {
				n := newSentNotification(emailID)
				m.findByProviderRefFn = func(_ context.Context, ref string) (*entities.Notification, error) {
					if ref == emailID {
						return n, nil
					}
					return nil, nil
				}
			},
			wantStatus:        http.StatusOK,
			wantUpdatedStatus: entities.StatusFailed,
		},
		{
			name:          "email.opened tracking event returns 200",
			webhookSecret: "",
			body: makeWebhookBody(t, "email.opened", map[string]string{
				"email_id": emailID,
			}),
			setupRepo:    func(_ *mockNotificationRepo) {},
			wantStatus:   http.StatusOK,
			wantNoUpdate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockNotificationRepo{}
			tt.setupRepo(repo)

			handler := handlers.NewWebhookHandler(repo, tt.webhookSecret, newTestLogger())

			req := httptest.NewRequest(http.MethodPost, "/webhooks/resend", bytes.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}

			rec := httptest.NewRecorder()
			handler.HandleResendWebhook(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantNoUpdate {
				if repo.updatedNotification != nil {
					t.Errorf("expected no update, got status %s", repo.updatedNotification.Status)
				}
				return
			}

			if repo.updatedNotification == nil {
				t.Fatal("expected notification update, got nil")
			}

			if repo.updatedNotification.Status != tt.wantUpdatedStatus {
				t.Errorf("updated status = %s, want %s", repo.updatedNotification.Status, tt.wantUpdatedStatus)
			}
		})
	}
}

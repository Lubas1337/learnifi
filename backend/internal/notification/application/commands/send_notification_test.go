package commands_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/google/uuid"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
	"lubax.net/internal/notification/application/commands"
)

type mockNotifRepo struct {
	notification *entities.Notification
	created      *entities.Notification
	updated      *entities.Notification
	findErr      error
	createErr    error
	updateErr    error
}

func (m *mockNotifRepo) FindByID(_ context.Context, _ uuid.UUID) (*entities.Notification, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	return m.notification, nil
}

func (m *mockNotifRepo) FindByProviderRef(_ context.Context, _ string) (*entities.Notification, error) {
	return nil, nil
}

func (m *mockNotifRepo) FindByUserID(_ context.Context, _ uuid.UUID, _, _ int) ([]*entities.Notification, error) {
	return nil, nil
}

func (m *mockNotifRepo) CountByUserID(_ context.Context, _ uuid.UUID) (int64, error) {
	return 0, nil
}

func (m *mockNotifRepo) Create(_ context.Context, n *entities.Notification) error {
	m.created = n
	return m.createErr
}

func (m *mockNotifRepo) Update(_ context.Context, n *entities.Notification) error {
	m.updated = n
	return m.updateErr
}

type mockPrefRepo struct {
	prefs     []*entities.NotificationPreference
	findErr   error
	upsertErr error
	upserted  *entities.NotificationPreference
}

func (m *mockPrefRepo) FindByUserID(_ context.Context, _ uuid.UUID) ([]*entities.NotificationPreference, error) {
	return m.prefs, m.findErr
}

func (m *mockPrefRepo) FindByUserAndType(_ context.Context, _ uuid.UUID, _ entities.NotificationType) ([]*entities.NotificationPreference, error) {
	return m.prefs, m.findErr
}

func (m *mockPrefRepo) Upsert(_ context.Context, p *entities.NotificationPreference) error {
	m.upserted = p
	return m.upsertErr
}

type mockRenderer struct {
	rendered ports.RenderedContent
	err      error
}

func (m *mockRenderer) Render(_ entities.NotificationTemplate) (ports.RenderedContent, error) {
	return m.rendered, m.err
}

func TestSendNotificationHandler_Handle(t *testing.T) {
	userID := uuid.New()
	logger := slog.Default()

	tests := []struct {
		name      string
		cmd       commands.SendNotificationCommand
		notifRepo *mockNotifRepo
		prefRepo  *mockPrefRepo
		renderer  *mockRenderer
		wantErr   bool
		errTarget error
	}{
		{
			name: "success with template rendering",
			cmd: commands.SendNotificationCommand{
				UserID:       userID,
				Channel:      entities.ChannelEmail,
				Type:         entities.TypeTransactional,
				TemplateName: "welcome",
				Subject:      "Welcome",
				Body:         "Hello {{.Name}}",
				Vars:         map[string]string{"Name": "Alice"},
				Metadata:     map[string]string{"to": "alice@example.com"},
			},
			notifRepo: &mockNotifRepo{},
			prefRepo:  &mockPrefRepo{prefs: nil},
			renderer: &mockRenderer{
				rendered: ports.RenderedContent{
					Subject: "Welcome to our service",
					HTML:    "<h1>Hello Alice</h1>",
					Text:    "Hello Alice",
				},
			},
			wantErr: false,
		},
		{
			name: "success with raw subject and body",
			cmd: commands.SendNotificationCommand{
				UserID:  userID,
				Channel: entities.ChannelInApp,
				Type:    entities.TypeSystem,
				Subject: "System alert",
				Body:    "Something happened",
			},
			notifRepo: &mockNotifRepo{},
			prefRepo:  &mockPrefRepo{prefs: nil},
			renderer:  &mockRenderer{},
			wantErr:   false,
		},
		{
			name: "channel disabled returns error",
			cmd: commands.SendNotificationCommand{
				UserID:  userID,
				Channel: entities.ChannelEmail,
				Type:    entities.TypeMarketing,
				Subject: "Promo",
				Body:    "Buy now",
			},
			notifRepo: &mockNotifRepo{},
			prefRepo: &mockPrefRepo{
				prefs: []*entities.NotificationPreference{
					{
						UserID:  userID,
						Type:    entities.TypeMarketing,
						Channel: entities.ChannelEmail,
						Enabled: false,
					},
				},
			},
			renderer:  &mockRenderer{},
			wantErr:   true,
			errTarget: domainerrors.ErrChannelDisabled,
		},
		{
			name: "empty preferences allows send",
			cmd: commands.SendNotificationCommand{
				UserID:  userID,
				Channel: entities.ChannelPush,
				Type:    entities.TypeTransactional,
				Subject: "Order shipped",
				Body:    "Your order is on the way",
			},
			notifRepo: &mockNotifRepo{},
			prefRepo:  &mockPrefRepo{prefs: []*entities.NotificationPreference{}},
			renderer:  &mockRenderer{},
			wantErr:   false,
		},
		{
			name: "preference repo error",
			cmd: commands.SendNotificationCommand{
				UserID:  userID,
				Channel: entities.ChannelEmail,
				Type:    entities.TypeTransactional,
				Subject: "Test",
				Body:    "Test",
			},
			notifRepo: &mockNotifRepo{},
			prefRepo:  &mockPrefRepo{findErr: errors.New("db connection lost")},
			renderer:  &mockRenderer{},
			wantErr:   true,
		},
		{
			name: "renderer error",
			cmd: commands.SendNotificationCommand{
				UserID:       userID,
				Channel:      entities.ChannelEmail,
				Type:         entities.TypeTransactional,
				TemplateName: "broken",
				Subject:      "Test",
				Body:         "Test",
			},
			notifRepo: &mockNotifRepo{},
			prefRepo:  &mockPrefRepo{prefs: nil},
			renderer:  &mockRenderer{err: errors.New("template parse failed")},
			wantErr:   true,
		},
		{
			name: "create repo error",
			cmd: commands.SendNotificationCommand{
				UserID:  userID,
				Channel: entities.ChannelEmail,
				Type:    entities.TypeTransactional,
				Subject: "Test",
				Body:    "Test",
			},
			notifRepo: &mockNotifRepo{createErr: errors.New("db write failed")},
			prefRepo:  &mockPrefRepo{prefs: nil},
			renderer:  &mockRenderer{},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := commands.NewSendNotificationHandler(
				tt.notifRepo,
				tt.prefRepo,
				tt.renderer,
				logger,
			)

			result, err := handler.Handle(context.Background(), tt.cmd)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.errTarget != nil && !errors.Is(err, tt.errTarget) {
					t.Errorf("expected error %v, got %v", tt.errTarget, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result.NotificationID == uuid.Nil {
				t.Error("expected non-nil notification ID")
			}

			if result.Status != entities.StatusPending {
				t.Errorf("expected status %s, got %s", entities.StatusPending, result.Status)
			}

			if tt.notifRepo.created == nil {
				t.Fatal("expected notification to be created in repo")
			}
		})
	}
}

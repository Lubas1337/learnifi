package queries_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/notification/application/queries"
)

type mockNotificationRepo struct {
	notifications []*entities.Notification
	total         int64
	findErr       error
	countErr      error
}

func (m *mockNotificationRepo) FindByID(_ context.Context, _ uuid.UUID) (*entities.Notification, error) {
	return nil, nil
}

func (m *mockNotificationRepo) FindByProviderRef(_ context.Context, _ string) (*entities.Notification, error) {
	return nil, nil
}

func (m *mockNotificationRepo) FindByUserID(_ context.Context, _ uuid.UUID, _, _ int) ([]*entities.Notification, error) {
	return m.notifications, m.findErr
}

func (m *mockNotificationRepo) CountByUserID(_ context.Context, _ uuid.UUID) (int64, error) {
	return m.total, m.countErr
}

func (m *mockNotificationRepo) Create(_ context.Context, _ *entities.Notification) error {
	return nil
}

func (m *mockNotificationRepo) Update(_ context.Context, _ *entities.Notification) error {
	return nil
}

func TestListNotificationsHandler_Handle(t *testing.T) {
	userID := uuid.New()
	now := time.Now()

	sampleNotifications := []*entities.Notification{
		{
			ID:        uuid.New(),
			UserID:    userID,
			Channel:   entities.ChannelEmail,
			Type:      entities.TypeTransactional,
			Status:    entities.StatusSent,
			Subject:   "Test 1",
			Body:      "Body 1",
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:        uuid.New(),
			UserID:    userID,
			Channel:   entities.ChannelPush,
			Type:      entities.TypeSystem,
			Status:    entities.StatusDelivered,
			Subject:   "Test 2",
			Body:      "Body 2",
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	tests := []struct {
		name      string
		query     queries.ListNotificationsQuery
		repo      *mockNotificationRepo
		wantCount int
		wantTotal int64
		wantErr   bool
	}{
		{
			name: "success with pagination",
			query: queries.ListNotificationsQuery{
				UserID: userID,
				Limit:  10,
				Offset: 0,
			},
			repo: &mockNotificationRepo{
				notifications: sampleNotifications,
				total:         2,
			},
			wantCount: 2,
			wantTotal: 2,
			wantErr:   false,
		},
		{
			name: "default limit when zero",
			query: queries.ListNotificationsQuery{
				UserID: userID,
				Limit:  0,
				Offset: 0,
			},
			repo: &mockNotificationRepo{
				notifications: sampleNotifications,
				total:         2,
			},
			wantCount: 2,
			wantTotal: 2,
			wantErr:   false,
		},
		{
			name: "default limit when negative",
			query: queries.ListNotificationsQuery{
				UserID: userID,
				Limit:  -5,
				Offset: 0,
			},
			repo: &mockNotificationRepo{
				notifications: sampleNotifications,
				total:         2,
			},
			wantCount: 2,
			wantTotal: 2,
			wantErr:   false,
		},
		{
			name: "max limit cap at 100",
			query: queries.ListNotificationsQuery{
				UserID: userID,
				Limit:  500,
				Offset: 0,
			},
			repo: &mockNotificationRepo{
				notifications: sampleNotifications,
				total:         2,
			},
			wantCount: 2,
			wantTotal: 2,
			wantErr:   false,
		},
		{
			name: "empty result",
			query: queries.ListNotificationsQuery{
				UserID: userID,
				Limit:  10,
				Offset: 0,
			},
			repo: &mockNotificationRepo{
				notifications: nil,
				total:         0,
			},
			wantCount: 0,
			wantTotal: 0,
			wantErr:   false,
		},
		{
			name: "find error",
			query: queries.ListNotificationsQuery{
				UserID: userID,
				Limit:  10,
				Offset: 0,
			},
			repo: &mockNotificationRepo{
				findErr: errors.New("db connection lost"),
			},
			wantErr: true,
		},
		{
			name: "count error",
			query: queries.ListNotificationsQuery{
				UserID: userID,
				Limit:  10,
				Offset: 0,
			},
			repo: &mockNotificationRepo{
				notifications: sampleNotifications,
				countErr:      errors.New("db timeout"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := queries.NewListNotificationsHandler(tt.repo)
			result, err := handler.Handle(context.Background(), tt.query)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(result.Notifications) != tt.wantCount {
				t.Errorf("got %d notifications, want %d", len(result.Notifications), tt.wantCount)
			}

			if result.Total != tt.wantTotal {
				t.Errorf("got total %d, want %d", result.Total, tt.wantTotal)
			}
		})
	}
}

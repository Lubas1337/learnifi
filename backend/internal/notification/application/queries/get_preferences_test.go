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

type mockPreferenceRepo struct {
	prefs []*entities.NotificationPreference
	err   error
}

func (m *mockPreferenceRepo) FindByUserID(_ context.Context, _ uuid.UUID) ([]*entities.NotificationPreference, error) {
	return m.prefs, m.err
}

func (m *mockPreferenceRepo) FindByUserAndType(_ context.Context, _ uuid.UUID, _ entities.NotificationType) ([]*entities.NotificationPreference, error) {
	return nil, nil
}

func (m *mockPreferenceRepo) Upsert(_ context.Context, _ *entities.NotificationPreference) error {
	return nil
}

func TestGetPreferencesHandler_Handle(t *testing.T) {
	userID := uuid.New()
	now := time.Now()

	samplePrefs := []*entities.NotificationPreference{
		{
			ID:        uuid.New(),
			UserID:    userID,
			Type:      entities.TypeTransactional,
			Channel:   entities.ChannelEmail,
			Enabled:   true,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:        uuid.New(),
			UserID:    userID,
			Type:      entities.TypeMarketing,
			Channel:   entities.ChannelPush,
			Enabled:   false,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	tests := []struct {
		name      string
		query     queries.GetPreferencesQuery
		repo      *mockPreferenceRepo
		wantCount int
		wantErr   bool
	}{
		{
			name:  "success",
			query: queries.GetPreferencesQuery{UserID: userID},
			repo: &mockPreferenceRepo{
				prefs: samplePrefs,
			},
			wantCount: 2,
			wantErr:   false,
		},
		{
			name:  "empty result",
			query: queries.GetPreferencesQuery{UserID: userID},
			repo: &mockPreferenceRepo{
				prefs: nil,
			},
			wantCount: 0,
			wantErr:   false,
		},
		{
			name:  "error propagation",
			query: queries.GetPreferencesQuery{UserID: userID},
			repo: &mockPreferenceRepo{
				err: errors.New("db connection refused"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := queries.NewGetPreferencesHandler(tt.repo)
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

			if len(result) != tt.wantCount {
				t.Errorf("got %d preferences, want %d", len(result), tt.wantCount)
			}
		})
	}
}

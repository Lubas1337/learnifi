package queries_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"lubax.net/internal/notification/application/queries"
)

type mockUnreadCounter struct {
	count int64
	err   error
}

func (m *mockUnreadCounter) CountUnreadByUserID(_ context.Context, _ uuid.UUID) (int64, error) {
	return m.count, m.err
}

func TestCountUnreadHandler_Handle(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name    string
		query   queries.CountUnreadQuery
		counter *mockUnreadCounter
		want    int64
		wantErr bool
	}{
		{
			name:    "success with unread",
			query:   queries.CountUnreadQuery{UserID: userID},
			counter: &mockUnreadCounter{count: 5},
			want:    5,
			wantErr: false,
		},
		{
			name:    "success zero unread",
			query:   queries.CountUnreadQuery{UserID: userID},
			counter: &mockUnreadCounter{count: 0},
			want:    0,
			wantErr: false,
		},
		{
			name:    "error propagation",
			query:   queries.CountUnreadQuery{UserID: userID},
			counter: &mockUnreadCounter{err: errors.New("db timeout")},
			want:    0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := queries.NewCountUnreadHandler(tt.counter)
			got, err := handler.Handle(context.Background(), tt.query)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Errorf("got count %d, want %d", got, tt.want)
			}
		})
	}
}

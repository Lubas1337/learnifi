package commands_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
	"lubax.net/internal/notification/application/commands"
)

func TestMarkReadHandler_Handle(t *testing.T) {
	userID := uuid.New()
	otherUserID := uuid.New()
	notifID := uuid.New()
	now := time.Now()
	logger := slog.Default()

	tests := []struct {
		name      string
		cmd       commands.MarkReadCommand
		repo      *mockNotifRepo
		wantErr   bool
		errTarget error
		wantUpdate bool
	}{
		{
			name: "mark read success",
			cmd: commands.MarkReadCommand{
				NotificationID: notifID,
				UserID:         userID,
			},
			repo: &mockNotifRepo{
				notification: &entities.Notification{
					ID:        notifID,
					UserID:    userID,
					Channel:   entities.ChannelEmail,
					Type:      entities.TypeTransactional,
					Status:    entities.StatusSent,
					Subject:   "Test",
					Body:      "Body",
					CreatedAt: now,
					UpdatedAt: now,
				},
			},
			wantErr:    false,
			wantUpdate: true,
		},
		{
			name: "notification not found",
			cmd: commands.MarkReadCommand{
				NotificationID: notifID,
				UserID:         userID,
			},
			repo: &mockNotifRepo{
				findErr: domainerrors.NewDomainError("find", domainerrors.ErrNotFound),
			},
			wantErr:   true,
			errTarget: domainerrors.ErrNotFound,
		},
		{
			name: "wrong user returns forbidden",
			cmd: commands.MarkReadCommand{
				NotificationID: notifID,
				UserID:         otherUserID,
			},
			repo: &mockNotifRepo{
				notification: &entities.Notification{
					ID:        notifID,
					UserID:    userID,
					Channel:   entities.ChannelEmail,
					Type:      entities.TypeTransactional,
					Status:    entities.StatusSent,
					Subject:   "Test",
					Body:      "Body",
					CreatedAt: now,
					UpdatedAt: now,
				},
			},
			wantErr:   true,
			errTarget: domainerrors.ErrForbidden,
		},
		{
			name: "already terminal is no-op",
			cmd: commands.MarkReadCommand{
				NotificationID: notifID,
				UserID:         userID,
			},
			repo: &mockNotifRepo{
				notification: &entities.Notification{
					ID:        notifID,
					UserID:    userID,
					Channel:   entities.ChannelEmail,
					Type:      entities.TypeTransactional,
					Status:    entities.StatusRead,
					Subject:   "Test",
					Body:      "Body",
					CreatedAt: now,
					UpdatedAt: now,
				},
			},
			wantErr:    false,
			wantUpdate: false,
		},
		{
			name: "update repo error",
			cmd: commands.MarkReadCommand{
				NotificationID: notifID,
				UserID:         userID,
			},
			repo: &mockNotifRepo{
				notification: &entities.Notification{
					ID:        notifID,
					UserID:    userID,
					Channel:   entities.ChannelEmail,
					Type:      entities.TypeTransactional,
					Status:    entities.StatusSent,
					Subject:   "Test",
					Body:      "Body",
					CreatedAt: now,
					UpdatedAt: now,
				},
				updateErr: errors.New("db write failed"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := commands.NewMarkReadHandler(tt.repo, logger)
			err := handler.Handle(context.Background(), tt.cmd)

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

			if tt.wantUpdate && tt.repo.updated == nil {
				t.Error("expected notification to be updated in repo")
			}

			if !tt.wantUpdate && tt.repo.updated != nil {
				t.Error("expected no update for terminal notification")
			}
		})
	}
}

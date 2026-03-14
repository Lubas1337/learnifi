package commands_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/notification/application/commands"
)

func TestUpdatePreferencesHandler_Handle(t *testing.T) {
	userID := uuid.New()
	logger := slog.Default()

	tests := []struct {
		name    string
		cmd     commands.UpdatePreferencesCommand
		repo    *mockPrefRepo
		wantErr bool
	}{
		{
			name: "update success",
			cmd: commands.UpdatePreferencesCommand{
				UserID:  userID,
				Type:    entities.TypeMarketing,
				Channel: entities.ChannelEmail,
				Enabled: false,
			},
			repo:    &mockPrefRepo{},
			wantErr: false,
		},
		{
			name: "enable channel",
			cmd: commands.UpdatePreferencesCommand{
				UserID:  userID,
				Type:    entities.TypeTransactional,
				Channel: entities.ChannelPush,
				Enabled: true,
			},
			repo:    &mockPrefRepo{},
			wantErr: false,
		},
		{
			name: "repo error propagation",
			cmd: commands.UpdatePreferencesCommand{
				UserID:  userID,
				Type:    entities.TypeSystem,
				Channel: entities.ChannelInApp,
				Enabled: true,
			},
			repo:    &mockPrefRepo{upsertErr: errors.New("db constraint violation")},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := commands.NewUpdatePreferencesHandler(tt.repo, logger)
			err := handler.Handle(context.Background(), tt.cmd)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.repo.upserted == nil {
				t.Error("expected preference to be upserted in repo")
			}
		})
	}
}

package commands_test

import (
	"context"
	"errors"
	"testing"

	"lubax.net/internal/storage/application/commands"
)

func TestDeleteFileHandler_Handle(t *testing.T) {
	logger := testLogger()

	tests := []struct {
		name    string
		key     string
		storage *mockStorage
		wantErr bool
	}{
		{
			name:    "successful delete",
			key:     "users/abc/avatar.png",
			storage: &mockStorage{},
			wantErr: false,
		},
		{
			name: "handle storage error",
			key:  "missing/file.png",
			storage: &mockStorage{
				deleteFn: func(_ context.Context, _ string) error {
					return errors.New("storage unavailable")
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := commands.NewDeleteFileHandler(tt.storage, logger)

			err := handler.Handle(context.Background(), tt.key)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestDeleteFileHandler_HandleMany(t *testing.T) {
	logger := testLogger()

	tests := []struct {
		name    string
		keys    []string
		storage *mockStorage
		wantErr bool
	}{
		{
			name:    "successful delete many",
			keys:    []string{"file1.png", "file2.jpg", "file3.webp"},
			storage: &mockStorage{},
			wantErr: false,
		},
		{
			name:    "empty keys returns nil",
			keys:    []string{},
			storage: &mockStorage{},
			wantErr: false,
		},
		{
			name: "handle storage error on delete many",
			keys: []string{"file1.png", "file2.jpg"},
			storage: &mockStorage{
				deleteManyFn: func(_ context.Context, _ []string) error {
					return errors.New("batch delete failed")
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := commands.NewDeleteFileHandler(tt.storage, logger)

			err := handler.HandleMany(context.Background(), tt.keys)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

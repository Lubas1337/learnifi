package commands_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"lubax.net/internal/storage/application/commands"
	"lubax.net/internal/storage/application/ports"
	"lubax.net/internal/storage/domain/entities"
)

type mockStorage struct {
	uploadFn          func(ctx context.Context, input entities.UploadInput) (*entities.UploadOutput, error)
	presignUploadFn   func(ctx context.Context, key string, contentType string, expires time.Duration) (*entities.PresignResult, error)
	presignDownloadFn func(ctx context.Context, key string, expires time.Duration) (*entities.PresignResult, error)
	deleteFn          func(ctx context.Context, key string) error
	deleteManyFn      func(ctx context.Context, keys []string) error
	statFn            func(ctx context.Context, key string) (*entities.FileInfo, error)
	listFn            func(ctx context.Context, prefix string, limit int32) ([]entities.FileInfo, error)
}

var _ ports.FileStorage = (*mockStorage)(nil)

func (m *mockStorage) Upload(ctx context.Context, input entities.UploadInput) (*entities.UploadOutput, error) {
	if m.uploadFn != nil {
		return m.uploadFn(ctx, input)
	}
	return &entities.UploadOutput{Key: input.Key, ETag: "etag-123", Size: input.Size}, nil
}

func (m *mockStorage) PresignUpload(ctx context.Context, key string, contentType string, expires time.Duration) (*entities.PresignResult, error) {
	if m.presignUploadFn != nil {
		return m.presignUploadFn(ctx, key, contentType, expires)
	}
	return nil, nil
}

func (m *mockStorage) PresignDownload(ctx context.Context, key string, expires time.Duration) (*entities.PresignResult, error) {
	if m.presignDownloadFn != nil {
		return m.presignDownloadFn(ctx, key, expires)
	}
	return nil, nil
}

func (m *mockStorage) Delete(ctx context.Context, key string) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, key)
	}
	return nil
}

func (m *mockStorage) DeleteMany(ctx context.Context, keys []string) error {
	if m.deleteManyFn != nil {
		return m.deleteManyFn(ctx, keys)
	}
	return nil
}

func (m *mockStorage) Stat(ctx context.Context, key string) (*entities.FileInfo, error) {
	if m.statFn != nil {
		return m.statFn(ctx, key)
	}
	return nil, nil
}

func (m *mockStorage) List(ctx context.Context, prefix string, limit int32) ([]entities.FileInfo, error) {
	if m.listFn != nil {
		return m.listFn(ctx, prefix, limit)
	}
	return nil, nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func TestUploadFileHandler_Handle(t *testing.T) {
	logger := testLogger()
	maxSize := int64(5 * 1024 * 1024) // 5MB

	tests := []struct {
		name      string
		input     commands.UploadFileInput
		storage   *mockStorage
		wantErr   bool
		errTarget error
		validate  func(t *testing.T, out *entities.UploadOutput)
	}{
		{
			name: "successful upload with valid image",
			input: commands.UploadFileInput{
				Prefix:      "users/abc/avatars",
				Body:        bytes.NewReader([]byte("fake-image-data")),
				Size:        15,
				ContentType: "image/png",
				Filename:    "photo.png",
			},
			storage: &mockStorage{
				uploadFn: func(_ context.Context, input entities.UploadInput) (*entities.UploadOutput, error) {
					return &entities.UploadOutput{
						Key:  input.Key,
						ETag: "etag-abc",
						Size: input.Size,
					}, nil
				},
			},
			wantErr: false,
			validate: func(t *testing.T, out *entities.UploadOutput) {
				t.Helper()
				if out.Key == "" {
					t.Error("expected non-empty key")
				}
				if out.ETag != "etag-abc" {
					t.Errorf("etag = %q, want %q", out.ETag, "etag-abc")
				}
				if out.Size != 15 {
					t.Errorf("size = %d, want 15", out.Size)
				}
			},
		},
		{
			name: "reject invalid content type",
			input: commands.UploadFileInput{
				Prefix:      "docs",
				Body:        bytes.NewReader([]byte("pdf-data")),
				Size:        100,
				ContentType: "application/pdf",
				Filename:    "doc.pdf",
			},
			storage:   &mockStorage{},
			wantErr:   true,
			errTarget: entities.ErrInvalidContentType,
		},
		{
			name: "reject file exceeding max size",
			input: commands.UploadFileInput{
				Prefix:      "users/abc/avatars",
				Body:        bytes.NewReader([]byte("big-file")),
				Size:        10 * 1024 * 1024,
				ContentType: "image/jpeg",
				Filename:    "huge.jpg",
			},
			storage:   &mockStorage{},
			wantErr:   true,
			errTarget: entities.ErrFileTooLarge,
		},
		{
			name: "correct key generation with prefix",
			input: commands.UploadFileInput{
				Prefix:      "users/123/photos",
				Body:        bytes.NewReader([]byte("img")),
				Size:        3,
				ContentType: "image/webp",
				Filename:    "pic.webp",
			},
			storage: &mockStorage{
				uploadFn: func(_ context.Context, input entities.UploadInput) (*entities.UploadOutput, error) {
					if !strings.HasPrefix(input.Key, "users/123/photos/") {
						t.Errorf("key %q does not start with expected prefix", input.Key)
					}
					if !strings.HasSuffix(input.Key, ".webp") {
						t.Errorf("key %q does not end with .webp", input.Key)
					}
					return &entities.UploadOutput{Key: input.Key, ETag: "e", Size: input.Size}, nil
				},
			},
			wantErr: false,
			validate: func(t *testing.T, out *entities.UploadOutput) {
				t.Helper()
				if !strings.HasPrefix(out.Key, "users/123/photos/") {
					t.Errorf("key %q does not have expected prefix", out.Key)
				}
				if !strings.HasSuffix(out.Key, ".webp") {
					t.Errorf("key %q does not end with .webp", out.Key)
				}
			},
		},
		{
			name: "storage error propagates",
			input: commands.UploadFileInput{
				Prefix:      "test",
				Body:        bytes.NewReader([]byte("data")),
				Size:        4,
				ContentType: "image/gif",
				Filename:    "anim.gif",
			},
			storage: &mockStorage{
				uploadFn: func(_ context.Context, _ entities.UploadInput) (*entities.UploadOutput, error) {
					return nil, errors.New("s3 timeout")
				},
			},
			wantErr: true,
		},
		{
			name: "extension inferred from content type when filename has no extension",
			input: commands.UploadFileInput{
				Prefix:      "avatars",
				Body:        bytes.NewReader([]byte("img")),
				Size:        3,
				ContentType: "image/jpeg",
				Filename:    "noext",
			},
			storage: &mockStorage{
				uploadFn: func(_ context.Context, input entities.UploadInput) (*entities.UploadOutput, error) {
					if !strings.HasSuffix(input.Key, ".jpg") {
						t.Errorf("expected .jpg suffix for jpeg content type, got key %q", input.Key)
					}
					return &entities.UploadOutput{Key: input.Key, ETag: "e", Size: input.Size}, nil
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := commands.NewUploadFileHandler(tt.storage, maxSize, logger)

			out, err := handler.Handle(context.Background(), tt.input)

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

			if out == nil {
				t.Fatal("expected non-nil output")
			}

			if tt.validate != nil {
				tt.validate(t, out)
			}
		})
	}
}

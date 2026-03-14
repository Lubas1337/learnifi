package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"lubax.net/internal/storage/application/commands"
	"lubax.net/internal/storage/application/ports"
	"lubax.net/internal/storage/domain/entities"
	"lubax.net/internal/storage/infrastructure/http/handlers"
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
	return &entities.PresignResult{
		URL:       "https://storage.example.com/presign/" + key,
		ExpiresAt: time.Now().Add(expires),
	}, nil
}

func (m *mockStorage) PresignDownload(ctx context.Context, key string, expires time.Duration) (*entities.PresignResult, error) {
	if m.presignDownloadFn != nil {
		return m.presignDownloadFn(ctx, key, expires)
	}
	return &entities.PresignResult{
		URL:       "https://storage.example.com/download/" + key,
		ExpiresAt: time.Now().Add(expires),
	}, nil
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

func newTestHandler(storage *mockStorage) *handlers.StorageHandler {
	logger := testLogger()
	maxFileSize := int64(5 * 1024 * 1024)
	presignTTL := 15 * time.Minute

	uploadHandler := commands.NewUploadFileHandler(storage, maxFileSize, logger)
	deleteHandler := commands.NewDeleteFileHandler(storage, logger)
	presignHandler := commands.NewPresignURLHandler(storage, presignTTL, logger)

	return handlers.NewStorageHandler(uploadHandler, deleteHandler, presignHandler, logger)
}

func createMultipartRequest(t *testing.T, fieldName, filename, contentType string, body []byte) (*http.Request, string) {
	t.Helper()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreatePart(map[string][]string{
		"Content-Disposition": {fmt.Sprintf(`form-data; name=%q; filename=%q`, fieldName, filename)},
		"Content-Type":        {contentType},
	})
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}

	if _, err := io.Copy(part, bytes.NewReader(body)); err != nil {
		t.Fatalf("copy file data: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/storage/upload", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	return req, writer.FormDataContentType()
}

func marshalBody(t *testing.T, v any) *bytes.Reader {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	return bytes.NewReader(b)
}

func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(v); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}

func TestStorageHandler_Upload(t *testing.T) {
	tests := []struct {
		name       string
		storage    *mockStorage
		fieldName  string
		filename   string
		fileType   string
		fileBody   []byte
		wantStatus int
		wantErr    string
	}{
		{
			name:       "successful multipart upload returns 201",
			storage:    &mockStorage{},
			fieldName:  "file",
			filename:   "avatar.png",
			fileType:   "image/png",
			fileBody:   []byte("fake-png-data"),
			wantStatus: http.StatusCreated,
		},
		{
			name:       "invalid content type returns 415",
			storage:    &mockStorage{},
			fieldName:  "file",
			filename:   "document.pdf",
			fileType:   "application/pdf",
			fileBody:   []byte("pdf-data"),
			wantStatus: http.StatusUnsupportedMediaType,
		},
		{
			name:    "file too large returns 413",
			storage: &mockStorage{},
			fieldName: "file",
			filename:  "huge.png",
			fileType:  "image/png",
			fileBody:  make([]byte, 6*1024*1024),
			wantStatus: http.StatusRequestEntityTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(tt.storage)

			req, _ := createMultipartRequest(t, tt.fieldName, tt.filename, tt.fileType, tt.fileBody)
			rec := httptest.NewRecorder()

			h.Upload(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			if tt.wantStatus == http.StatusCreated {
				var resp struct {
					Data struct {
						Key  string `json:"key"`
						ETag string `json:"etag"`
						Size int64  `json:"size"`
					} `json:"data"`
				}
				decodeResponse(t, rec, &resp)
				if resp.Data.Key == "" {
					t.Error("expected non-empty key in response")
				}
			}
		})
	}
}

func TestStorageHandler_PresignUpload(t *testing.T) {
	tests := []struct {
		name       string
		storage    *mockStorage
		body       any
		wantStatus int
	}{
		{
			name:    "valid request returns presigned URL",
			storage: &mockStorage{},
			body: map[string]string{
				"prefix":       "users/123/photos",
				"filename":     "photo.jpg",
				"content_type": "image/jpeg",
			},
			wantStatus: http.StatusOK,
		},
		{
			name:    "invalid content type returns error",
			storage: &mockStorage{},
			body: map[string]string{
				"prefix":       "docs",
				"filename":     "file.txt",
				"content_type": "text/plain",
			},
			wantStatus: http.StatusUnsupportedMediaType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(tt.storage)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/storage/presign/upload", marshalBody(t, tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.PresignUpload(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			if tt.wantStatus == http.StatusOK {
				var resp struct {
					Data struct {
						URL       string `json:"url"`
						Key       string `json:"key"`
						ExpiresAt string `json:"expires_at"`
					} `json:"data"`
				}
				decodeResponse(t, rec, &resp)
				if resp.Data.URL == "" {
					t.Error("expected non-empty URL")
				}
				if resp.Data.Key == "" {
					t.Error("expected non-empty key")
				}
				if resp.Data.ExpiresAt == "" {
					t.Error("expected non-empty expires_at")
				}
			}
		})
	}
}

func TestStorageHandler_PresignDownload(t *testing.T) {
	storage := &mockStorage{}
	h := newTestHandler(storage)

	body := marshalBody(t, map[string]string{
		"key": "users/123/photos/abc.jpg",
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/storage/presign/download", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.PresignDownload(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d, body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var resp struct {
		Data struct {
			URL       string `json:"url"`
			ExpiresAt string `json:"expires_at"`
		} `json:"data"`
	}
	decodeResponse(t, rec, &resp)

	if resp.Data.URL == "" {
		t.Error("expected non-empty URL")
	}
	if resp.Data.ExpiresAt == "" {
		t.Error("expected non-empty expires_at")
	}
}

func TestStorageHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		storage    *mockStorage
		body       any
		wantStatus int
	}{
		{
			name:    "valid request returns 200",
			storage: &mockStorage{},
			body: map[string][]string{
				"keys": {"users/123/avatar.png"},
			},
			wantStatus: http.StatusOK,
		},
		{
			name:    "delete multiple keys",
			storage: &mockStorage{},
			body: map[string][]string{
				"keys": {"file1.png", "file2.jpg"},
			},
			wantStatus: http.StatusOK,
		},
		{
			name:    "empty keys returns 400",
			storage: &mockStorage{},
			body: map[string][]string{
				"keys": {},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "storage error returns 500",
			storage: &mockStorage{
				deleteFn: func(_ context.Context, _ string) error {
					return errors.New("storage failure")
				},
			},
			body: map[string][]string{
				"keys": {"file.png"},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(tt.storage)

			req := httptest.NewRequest(http.MethodDelete, "/api/v1/storage", marshalBody(t, tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.Delete(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			if tt.wantStatus == http.StatusOK {
				var resp struct {
					Data struct {
						Deleted int `json:"deleted"`
					} `json:"data"`
				}
				decodeResponse(t, rec, &resp)
				if resp.Data.Deleted == 0 {
					t.Error("expected deleted count > 0")
				}
			}
		})
	}
}

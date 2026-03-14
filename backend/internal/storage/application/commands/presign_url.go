package commands

import (
	"context"
	"fmt"
	"log/slog"
	"path"
	"time"

	"lubax.net/internal/storage/application/ports"
	"lubax.net/internal/storage/domain/entities"
)

// PresignUploadInput содержит параметры для генерации presigned upload URL.
type PresignUploadInput struct {
	Prefix      string
	Filename    string
	ContentType string
}

// PresignURLHandler генерирует presigned URLs для upload и download.
type PresignURLHandler struct {
	storage    ports.FileStorage
	presignTTL time.Duration
	logger     *slog.Logger
}

// NewPresignURLHandler создаёт PresignURLHandler.
func NewPresignURLHandler(storage ports.FileStorage, presignTTL time.Duration, logger *slog.Logger) *PresignURLHandler {
	return &PresignURLHandler{storage: storage, presignTTL: presignTTL, logger: logger}
}

// HandleUpload генерирует presigned URL для загрузки файла.
func (h *PresignURLHandler) HandleUpload(ctx context.Context, input PresignUploadInput) (*entities.PresignResult, string, error) {
	if !AllowedImageTypes[input.ContentType] {
		return nil, "", fmt.Errorf("%w: %s", entities.ErrInvalidContentType, input.ContentType)
	}

	ext := path.Ext(input.Filename)
	if ext == "" {
		ext = extensionFromContentType(input.ContentType)
	}

	key := generateKey(input.Prefix, ext)

	result, err := h.storage.PresignUpload(ctx, key, input.ContentType, h.presignTTL)
	if err != nil {
		return nil, "", fmt.Errorf("presign upload: %w", err)
	}

	h.logger.Info("presigned upload URL generated", "key", key)
	return result, key, nil
}

// HandleDownload генерирует presigned URL для скачивания файла.
func (h *PresignURLHandler) HandleDownload(ctx context.Context, key string) (*entities.PresignResult, error) {
	result, err := h.storage.PresignDownload(ctx, key, h.presignTTL)
	if err != nil {
		return nil, fmt.Errorf("presign download: %w", err)
	}

	return result, nil
}

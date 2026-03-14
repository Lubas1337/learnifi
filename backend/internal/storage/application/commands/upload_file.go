package commands

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"path"
	"strings"

	"github.com/google/uuid"

	"lubax.net/internal/storage/application/ports"
	"lubax.net/internal/storage/domain/entities"
)

// AllowedImageTypes contains accepted MIME types for image uploads.
var AllowedImageTypes = map[string]bool{
	"image/jpeg":    true,
	"image/png":     true,
	"image/webp":    true,
	"image/gif":     true,
	"image/svg+xml": true,
}

// UploadFileInput содержит параметры для загрузки файла через use case.
type UploadFileInput struct {
	Prefix      string    // key prefix, e.g. "users/{id}/avatars"
	Body        io.Reader
	Size        int64
	ContentType string
	Filename    string // original filename for extension extraction
}

// UploadFileHandler оркестрирует загрузку файла.
type UploadFileHandler struct {
	storage     ports.FileStorage
	maxFileSize int64
	logger      *slog.Logger
}

// NewUploadFileHandler создаёт UploadFileHandler.
func NewUploadFileHandler(storage ports.FileStorage, maxFileSize int64, logger *slog.Logger) *UploadFileHandler {
	return &UploadFileHandler{storage: storage, maxFileSize: maxFileSize, logger: logger}
}

// Handle выполняет загрузку файла с валидацией типа и размера.
func (h *UploadFileHandler) Handle(ctx context.Context, input UploadFileInput) (*entities.UploadOutput, error) {
	if !AllowedImageTypes[input.ContentType] {
		return nil, fmt.Errorf("%w: %s", entities.ErrInvalidContentType, input.ContentType)
	}

	if input.Size > h.maxFileSize {
		return nil, fmt.Errorf("%w: %d bytes (max %d)", entities.ErrFileTooLarge, input.Size, h.maxFileSize)
	}

	ext := path.Ext(input.Filename)
	if ext == "" {
		ext = extensionFromContentType(input.ContentType)
	}

	key := generateKey(input.Prefix, ext)

	out, err := h.storage.Upload(ctx, entities.UploadInput{
		Key:         key,
		Body:        input.Body,
		Size:        input.Size,
		ContentType: input.ContentType,
	})
	if err != nil {
		return nil, fmt.Errorf("upload file: %w", err)
	}

	h.logger.Info("file uploaded", "key", out.Key, "size", out.Size)
	return out, nil
}

func generateKey(prefix string, ext string) string {
	id := uuid.NewString()
	prefix = strings.TrimSuffix(prefix, "/")
	if prefix == "" {
		return id + ext
	}
	return prefix + "/" + id + ext
}

func extensionFromContentType(ct string) string {
	switch ct {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "image/svg+xml":
		return ".svg"
	default:
		return ""
	}
}

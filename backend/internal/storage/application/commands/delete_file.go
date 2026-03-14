package commands

import (
	"context"
	"fmt"
	"log/slog"

	"lubax.net/internal/storage/application/ports"
)

// DeleteFileHandler оркестрирует удаление файла.
type DeleteFileHandler struct {
	storage ports.FileStorage
	logger  *slog.Logger
}

// NewDeleteFileHandler создаёт DeleteFileHandler.
func NewDeleteFileHandler(storage ports.FileStorage, logger *slog.Logger) *DeleteFileHandler {
	return &DeleteFileHandler{storage: storage, logger: logger}
}

// Handle удаляет один файл по ключу.
func (h *DeleteFileHandler) Handle(ctx context.Context, key string) error {
	if err := h.storage.Delete(ctx, key); err != nil {
		return fmt.Errorf("delete file %s: %w", key, err)
	}

	h.logger.Info("file deleted", "key", key)
	return nil
}

// HandleMany удаляет несколько файлов за один запрос.
func (h *DeleteFileHandler) HandleMany(ctx context.Context, keys []string) error {
	if len(keys) == 0 {
		return nil
	}

	if err := h.storage.DeleteMany(ctx, keys); err != nil {
		return fmt.Errorf("delete %d files: %w", len(keys), err)
	}

	h.logger.Info("files deleted", "count", len(keys))
	return nil
}

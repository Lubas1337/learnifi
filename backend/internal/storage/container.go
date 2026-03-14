package storage

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"lubax.net/internal/config"
	"lubax.net/internal/storage/application/commands"
	storagehandlers "lubax.net/internal/storage/infrastructure/http/handlers"
	"lubax.net/internal/storage/infrastructure/providers"
)

// Container содержит зависимости storage модуля.
type Container struct {
	StorageHandler *storagehandlers.StorageHandler
}

// NewContainer создаёт и связывает компоненты storage модуля.
func NewContainer(ctx context.Context, cfg config.StorageConfig, logger *slog.Logger) (*Container, error) {
	storage, err := providers.NewR2Storage(ctx, cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("init r2 storage: %w", err)
	}

	logger.Info("storage initialized",
		"bucket", cfg.Bucket,
		"endpoint", cfg.Endpoint,
		"max_file_size", cfg.MaxFileSize,
	)

	presignTTL := time.Duration(cfg.PresignTTL) * time.Second

	uploadHandler := commands.NewUploadFileHandler(storage, cfg.MaxFileSize, logger)
	deleteHandler := commands.NewDeleteFileHandler(storage, logger)
	presignHandler := commands.NewPresignURLHandler(storage, presignTTL, logger)

	storageHTTPHandler := storagehandlers.NewStorageHandler(uploadHandler, deleteHandler, presignHandler, logger)

	return &Container{
		StorageHandler: storageHTTPHandler,
	}, nil
}

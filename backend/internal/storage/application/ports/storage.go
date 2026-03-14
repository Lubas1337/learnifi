package ports

import (
	"context"
	"time"

	"lubax.net/internal/storage/domain/entities"
)

// FileStorage определяет контракт для объектного хранилища.
type FileStorage interface {
	Upload(ctx context.Context, input entities.UploadInput) (*entities.UploadOutput, error)
	PresignUpload(ctx context.Context, key string, contentType string, expires time.Duration) (*entities.PresignResult, error)
	PresignDownload(ctx context.Context, key string, expires time.Duration) (*entities.PresignResult, error)
	Delete(ctx context.Context, key string) error
	DeleteMany(ctx context.Context, keys []string) error
	Stat(ctx context.Context, key string) (*entities.FileInfo, error)
	List(ctx context.Context, prefix string, limit int32) ([]entities.FileInfo, error)
}

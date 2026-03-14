package entities

import (
	"io"
	"time"
)

// FileInfo содержит метаданные файла в хранилище.
type FileInfo struct {
	Key          string
	Size         int64
	ContentType  string
	ETag         string
	LastModified time.Time
}

// UploadInput содержит параметры для загрузки файла.
type UploadInput struct {
	Key         string            // storage path: "users/uuid/avatar.jpg"
	Body        io.Reader
	Size        int64             // -1 if unknown
	ContentType string            // detected if empty
	Metadata    map[string]string // custom x-amz-meta-* headers
}

// UploadOutput содержит результат загрузки.
type UploadOutput struct {
	Key  string
	ETag string
	Size int64
}

// PresignResult содержит presigned URL и его срок действия.
type PresignResult struct {
	URL       string
	ExpiresAt time.Time
}

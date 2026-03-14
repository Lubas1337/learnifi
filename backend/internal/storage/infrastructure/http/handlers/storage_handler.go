package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"lubax.net/internal/storage/application/commands"
	"lubax.net/internal/storage/domain/entities"
	"lubax.net/pkg/httputil"
)

// StorageHandler обрабатывает HTTP запросы для файлового хранилища.
type StorageHandler struct {
	upload  *commands.UploadFileHandler
	delete  *commands.DeleteFileHandler
	presign *commands.PresignURLHandler
	logger  *slog.Logger
}

// NewStorageHandler создаёт StorageHandler.
func NewStorageHandler(
	upload *commands.UploadFileHandler,
	delete *commands.DeleteFileHandler,
	presign *commands.PresignURLHandler,
	logger *slog.Logger,
) *StorageHandler {
	return &StorageHandler{
		upload:  upload,
		delete:  delete,
		presign: presign,
		logger:  logger,
	}
}

type presignUploadRequest struct {
	Prefix      string `json:"prefix"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
}

type presignUploadResponse struct {
	URL       string `json:"url"`
	Key       string `json:"key"`
	ExpiresAt string `json:"expires_at"`
}

type presignDownloadRequest struct {
	Key string `json:"key"`
}

type presignDownloadResponse struct {
	URL       string `json:"url"`
	ExpiresAt string `json:"expires_at"`
}

type uploadResponse struct {
	Key  string `json:"key"`
	ETag string `json:"etag"`
	Size int64  `json:"size"`
}

type deleteRequest struct {
	Keys []string `json:"keys"`
}

// Upload обрабатывает multipart file upload.
// POST /api/v1/storage/upload
func (h *StorageHandler) Upload(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("file")
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "missing or invalid file field")
		return
	}
	defer file.Close()

	prefix := r.FormValue("prefix")
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = r.FormValue("content_type")
	}

	out, err := h.upload.Handle(r.Context(), commands.UploadFileInput{
		Prefix:      prefix,
		Body:        file,
		Size:        header.Size,
		ContentType: contentType,
		Filename:    header.Filename,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.JSON(w, http.StatusCreated, uploadResponse{
		Key:  out.Key,
		ETag: out.ETag,
		Size: out.Size,
	})
}

// PresignUpload генерирует presigned URL для клиентской загрузки.
// POST /api/v1/storage/presign/upload
func (h *StorageHandler) PresignUpload(w http.ResponseWriter, r *http.Request) {
	var req presignUploadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, key, err := h.presign.HandleUpload(r.Context(), commands.PresignUploadInput{
		Prefix:      req.Prefix,
		Filename:    req.Filename,
		ContentType: req.ContentType,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, presignUploadResponse{
		URL:       result.URL,
		Key:       key,
		ExpiresAt: result.ExpiresAt.Format("2006-01-02T15:04:05Z"),
	})
}

// PresignDownload генерирует presigned URL для скачивания.
// POST /api/v1/storage/presign/download
func (h *StorageHandler) PresignDownload(w http.ResponseWriter, r *http.Request) {
	var req presignDownloadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := h.presign.HandleDownload(r.Context(), req.Key)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, presignDownloadResponse{
		URL:       result.URL,
		ExpiresAt: result.ExpiresAt.Format("2006-01-02T15:04:05Z"),
	})
}

// Delete удаляет файл(ы).
// DELETE /api/v1/storage
func (h *StorageHandler) Delete(w http.ResponseWriter, r *http.Request) {
	var req deleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.Keys) == 0 {
		httputil.Error(w, http.StatusBadRequest, "keys required")
		return
	}

	if len(req.Keys) == 1 {
		if err := h.delete.Handle(r.Context(), req.Keys[0]); err != nil {
			h.handleError(w, err)
			return
		}
	} else {
		if err := h.delete.HandleMany(r.Context(), req.Keys); err != nil {
			h.handleError(w, err)
			return
		}
	}

	httputil.JSON(w, http.StatusOK, map[string]int{"deleted": len(req.Keys)})
}

func (h *StorageHandler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, entities.ErrFileNotFound):
		httputil.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, entities.ErrFileTooLarge):
		httputil.Error(w, http.StatusRequestEntityTooLarge, err.Error())
	case errors.Is(err, entities.ErrInvalidContentType):
		httputil.Error(w, http.StatusUnsupportedMediaType, err.Error())
	case errors.Is(err, entities.ErrStorageUnavailable):
		httputil.Error(w, http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, entities.ErrStoragePermission):
		httputil.Error(w, http.StatusForbidden, err.Error())
	default:
		h.logger.Error("storage handler error", "error", err)
		httputil.Error(w, http.StatusInternalServerError, "internal server error")
	}
}

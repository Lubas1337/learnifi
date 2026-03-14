package entities

import "errors"

var (
	ErrFileNotFound       = errors.New("file not found")
	ErrFileTooLarge       = errors.New("file exceeds size limit")
	ErrInvalidContentType = errors.New("content type not allowed")
	ErrStorageUnavailable = errors.New("storage temporarily unavailable")
	ErrStoragePermission  = errors.New("storage access denied")
)

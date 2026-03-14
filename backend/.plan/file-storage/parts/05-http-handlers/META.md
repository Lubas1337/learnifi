# 05 — HTTP handlers

Status: blocked
Size: M
Deps: 03, 04
Agent: auto
Delegatable: yes

## Description
HTTP endpoints для upload, presigned URL generation, delete.

## Tasks
1. Создать `internal/storage/infrastructure/http/handlers/storage_handler.go`:
   - POST /api/v1/storage/upload — multipart file upload (http.MaxBytesReader)
   - POST /api/v1/storage/presign/upload — get presigned PUT URL
   - POST /api/v1/storage/presign/download — get presigned GET URL
   - DELETE /api/v1/storage/{key} — delete file
2. Создать doc.go для пакета
3. JSON request/response types: PresignRequest, PresignResponse, UploadResponse, etc.

## Files Affected
- internal/storage/infrastructure/http/handlers/storage_handler.go (new)
- internal/storage/infrastructure/http/handlers/doc.go (new)

## Notes
- http.MaxBytesReader для enforcement max file size на уровне HTTP
- Authenticated endpoints — использовать existing auth middleware
- Skill hint: api-design, go-google-style-guide

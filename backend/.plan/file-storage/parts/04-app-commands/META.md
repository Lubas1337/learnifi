# 04 — Application commands

Status: blocked
Size: M
Deps: 02
Agent: auto
Delegatable: yes

## Description
Use cases: upload file, delete file, generate presigned URLs.

## Tasks
1. Создать `internal/storage/application/commands/upload_file.go` — UploadFileHandler (валидация content-type, size limits, key generation, delegation to port)
2. Создать `internal/storage/application/commands/delete_file.go` — DeleteFileHandler
3. Создать `internal/storage/application/commands/presign_url.go` — PresignUploadHandler, PresignDownloadHandler

## Files Affected
- internal/storage/application/commands/upload_file.go (new)
- internal/storage/application/commands/delete_file.go (new)
- internal/storage/application/commands/presign_url.go (new)

## Notes
- Key generation: `{prefix}/{uuid}.{ext}` — prefix from request, uuid auto-generated
- Validation: allowed content types whitelist (images by default), max size from config
- Skill hint: go-google-best-practices

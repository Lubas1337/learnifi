# 03 — R2 adapter

Status: blocked
Size: L
Deps: 01, 02
Agent: auto
Delegatable: yes

## Description
Реализация FileStorage порта для Cloudflare R2 через aws-sdk-go-v2.

## Tasks
1. Создать `internal/storage/infrastructure/providers/doc.go`
2. Создать `internal/storage/infrastructure/providers/r2.go`:
   - NewR2Storage(cfg, logger) → R2Storage
   - Инициализация s3.Client с R2 endpoint, static credentials, region "auto"
   - Upload: PutObject с content-type detection (mimetype.Detect)
   - PresignUpload: PresignPutObject с locked ContentType
   - PresignDownload: PresignGetObject
   - Delete: DeleteObject
   - DeleteMany: DeleteObjects (batch до 1000)
   - Stat: HeadObject → FileInfo
   - List: ListObjectsV2 с paginator
3. Добавить OTel tracing spans на каждую операцию
4. Обработка R2-специфичных ошибок (NoSuchKey, NoSuchBucket → domain errors)
5. Content-type detection через gabriel-vasile/mimetype (magic bytes)

## Files Affected
- internal/storage/infrastructure/providers/r2.go (new)
- internal/storage/infrastructure/providers/doc.go (new)

## Notes
- R2 region = "auto", UsePathStyle = true
- PresignPutObject — lock ContentType в signature для безопасности
- io.LimitReader для enforcement max file size
- Skill hint: go-senior-developer, backend-patterns

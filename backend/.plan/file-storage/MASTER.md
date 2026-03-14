# File Storage

## Vision
Production-ready файловый модуль для Cloudflare R2 (S3-compatible) с presigned URLs, content-type detection и hexagonal-архитектурой.

## Goals
1. FileStorage порт + R2 адаптер через `aws-sdk-go-v2`
2. HTTP API: direct upload, presigned download/upload, delete
3. Конфигурация через `config.yaml` + env overrides
4. Тесты: unit (mock interface) + integration (gofakes3)
5. Content-type detection, size limits, namespaced key generation

## Parts

| # | Part | Slug | Deps | Size | Status | Agent |
|---|------|------|------|------|--------|-------|
| 01 | Config & Dependencies | config-deps | — | S | ready | none |
| 02 | Domain entities & Port interface | domain-ports | — | M | ready | auto |
| 03 | R2 adapter | r2-adapter | 01, 02 | L | blocked | auto |
| 04 | Application commands | app-commands | 02 | M | blocked | auto |
| 05 | HTTP handlers | http-handlers | 03, 04 | M | blocked | auto |
| 06 | Container & wiring | container-wiring | 01-05 | S | blocked | none |
| 07 | Tests | tests | 01-06 | M | blocked | auto |

## Key Decisions
- **SDK**: `aws-sdk-go-v2` — официальная рекомендация Cloudflare для R2
- **Key strategy**: namespaced by entity + UUID (`users/{id}/avatars/{uuid}.jpg`)
- **Content-type**: magic bytes via `gabriel-vasile/mimetype` (уже indirect dep)
- **Presigned URLs**: PUT для upload, GET для download (R2 не поддерживает POST multipart)
- **Тесты**: `gofakes3` — in-process S3 mock, без Docker

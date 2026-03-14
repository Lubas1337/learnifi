# Pre-Plan Research: File Storage Module

## Codebase Analysis

### Existing Module Patterns
- `internal/ai/` — container.go + application/ports + domain/entities + infrastructure/providers
- `internal/notification/` — аналогичная структура, container.go wired в app/container.go
- Config: yaml + env overrides через `applyEnvOverrides()` в config.go
- Shared ports: `internal/application/ports/` для cross-module интерфейсов

### Dependencies (go.mod)
- `github.com/google/uuid` — уже используется
- `github.com/gabriel-vasile/mimetype` — indirect dep через go-playground/validator
- `github.com/aws/aws-sdk-go-v2` — НЕ в go.mod, нужно добавить

### Config Pattern
- `Config` struct с yaml tags + validator tags
- `defaults()` возвращает дефолты
- `applyEnvOverrides()` — переопределяет из env vars
- Секреты в yaml или env (AUTH_JWT_SECRET, AI_API_KEY)

## SDK Research

### aws-sdk-go-v2 vs minio-go
| Criterion | aws-sdk-go-v2 | minio-go |
|-----------|---------------|----------|
| Cloudflare рекомендация | Да (official) | Нет |
| Presigned URLs | Полная поддержка | Полная |
| Multipart upload | transfermanager | Встроенный |
| Экосистема | 5000+ проектов | Меньше |

**Решение**: `aws-sdk-go-v2` — official recommendation Cloudflare.

### R2 Limitations
- Нет ACLs → используем presigned URLs
- Нет object tagging → используем x-amz-meta-*
- Нет bucket versioning → soft-delete в БД
- Presigned URLs только на *.r2.cloudflarestorage.com (не custom domains)
- Presigned POST не поддерживается → только presigned PUT

## Architecture Decision

### Подход: отдельный модуль `internal/storage/`
По аналогии с `ai` и `notification`:
- Собственный container.go
- Порт FileStorage в application/ports/
- R2 адаптер в infrastructure/providers/
- HTTP handlers в infrastructure/http/handlers/

### Key Generation
Namespaced by entity + UUID: `users/{userID}/avatars/{uuid7}.jpg`
- Поддерживает listing по префиксу
- Human-readable, debuggable
- Совместимо с существующими UUID patterns

### Content-Type Detection
1. Client-provided Content-Type (если прошёл валидацию)
2. Magic bytes через mimetype.Detect()
3. Fallback: application/octet-stream

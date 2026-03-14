# Part 01: Foundation

- **Status**: done
- **Dependencies**: -
- **Parallel**: -
- **Delegatable**: yes
- **Size**: S
- **Branch**: feat/auth-foundation

## Goal
Создать доменные сущности, value objects, repository interfaces и конфигурацию для auth-модуля.

## Files Affected
- internal/domain/entities/user.go
- internal/domain/entities/session.go
- internal/domain/entities/credentials.go
- internal/domain/repositories/user_repository.go
- internal/domain/repositories/session_repository.go
- internal/domain/services/auth_service.go
- internal/domain/events/auth_events.go
- internal/config/config.go (добавить auth секцию)

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | Domain entities (User, Session, Credentials) | done |
| 02 | Repository interfaces | done |
| 03 | Auth domain service (password validation rules) | done |
| 04 | Domain events (UserRegistered, UserLoggedIn) | done |
| 05 | Auth config struct | done |

## Notes
- User: uuid, email, password_hash, role, email_verified, created_at, updated_at
- Session: uuid, user_id, refresh_token_hash, device_info, expires_at, created_at
- Credentials: value object для email+password, валидация по NIST
- Ref: [ADR-001](../../research/adr/001-auth-architecture.md)

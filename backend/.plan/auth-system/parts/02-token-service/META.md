# Part 02: Token Service

- **Status**: done
- **Dependencies**: 01-foundation
- **Parallel**: -
- **Delegatable**: yes
- **Size**: M
- **Branch**: feat/auth-token-service

## Goal
Реализовать JWT access token generation/validation и opaque refresh token с rotation и reuse detection.

## Files Affected
- internal/application/ports/token_port.go
- internal/infrastructure/auth/jwt_service.go
- internal/infrastructure/auth/password_hasher.go
- internal/infrastructure/persistence/session_postgres.go
- migrations/ (session table)

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | TokenService port (interface) | done |
| 02 | JWT service (golang-jwt/jwt v5) | done |
| 03 | Password hasher (argon2id) | done |
| 04 | Refresh token store (PostgreSQL) | done |
| 05 | Token rotation с reuse detection | done |

## Notes
- Access JWT: HS256, 15 min TTL, claims: sub, role, exp, iat
- Refresh: crypto/rand opaque, 14 days TTL, hashed в PostgreSQL
- Reuse detection: если refresh уже использован → инвалидировать всю token family
- Ref: [ADR-001](../../research/adr/001-auth-architecture.md)

# Part 04: Auth Middleware

- **Status**: done
- **Dependencies**: 02-token-service
- **Parallel**: with 03-auth-endpoints
- **Delegatable**: yes
- **Size**: S
- **Branch**: feat/auth-middleware

## Goal
Реализовать JWT validation middleware и rate limiting для auth endpoints.

## Files Affected
- internal/infrastructure/http/middleware/auth_middleware.go
- internal/infrastructure/http/middleware/rate_limiter.go
- internal/infrastructure/persistence/rate_limit_redis.go

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | JWT validation middleware (extract + validate + inject user to ctx) | done |
| 02 | Rate limiter (sliding window, Redis) | done |
| 03 | Rate limit config per endpoint | done |

## Notes
- Middleware: Authorization: Bearer <token> → validate → ctx.WithValue(user_id, role)
- Rate limits: login 5/min, register 3/min, refresh 10/min (per IP)
- Redis sliding window для rate limiting
- Ref: [ADR-001](../../research/adr/001-auth-architecture.md)

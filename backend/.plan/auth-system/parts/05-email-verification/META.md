# Part 05: Email Verification & Recovery

- **Status**: done
- **Dependencies**: 03-auth-endpoints
- **Parallel**: -
- **Delegatable**: yes
- **Size**: M
- **Branch**: feat/auth-email-verification

## Goal
Реализовать email verification flow и password recovery через email.

## Files Affected
- internal/application/commands/verify_email.go
- internal/application/commands/forgot_password.go
- internal/application/commands/reset_password.go
- internal/application/ports/email_port.go
- internal/infrastructure/external/email_sender.go
- internal/infrastructure/http/handlers/auth_handler.go (extend)
- migrations/ (verification_tokens table)

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | Email port (interface) + email sender adapter | done |
| 02 | Email verification flow (send token, verify) | done |
| 03 | Password recovery flow (forgot + reset) | done |
| 04 | Verification token storage (PostgreSQL, TTL) | done |

## Notes
- Email verification: non-blocking (разрешить базовый доступ до верификации)
- Verification token: crypto/rand, 1h TTL, одноразовый
- Recovery: "if account exists, we sent email" (не раскрывать существование)
- Reset token: 1h TTL, одноразовый
- Email port: интерфейс, адаптер можно подключить позже (SMTP, SendGrid, etc.)

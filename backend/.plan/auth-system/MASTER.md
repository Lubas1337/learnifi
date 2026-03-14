# Plan: Auth System

## Vision
Реализовать безопасную систему авторизации и регистрации с hybrid tokens (JWT + refresh), social login и хорошим UX.

## Goals
1. Email/password и social login (Google, Apple) авторизация
2. Hybrid tokens: JWT access (15 min) + opaque refresh (14 days) с rotation
3. RBAC через casbin
4. Rate limiting и security с первого дня
5. Progressive profiling UX для регистрации

## Parts

| # | Part | Status | Depends | Parallel | Size |
|---|------|--------|---------|----------|------|
| 01 | Foundation | done | - | - | S |
| 02 | Token Service | done | 01 | - | M |
| 03 | Auth Endpoints | done | 01, 02 | with 04 | M |
| 04 | Auth Middleware | done | 02 | with 03 | S |
| 05 | Email Verification & Recovery | done | 03 | - | M |
| 06 | Social Login | done | 03, 04 | with 07 | M |
| 07 | RBAC | done | 04 | with 06 | M |

## Research
- [001-auth-systems.md](../research/001-auth-systems.md) — Обзор подходов, библиотек и UX
- [ADR-001](../research/adr/001-auth-architecture.md) — Архитектурное решение: hybrid tokens, Go стек

## Constraints
- Domain NEVER импортирует infrastructure (hexagonal architecture)
- Только dependency injection, без глобальных переменных
- Argon2id для хеширования паролей (OWASP 2025)
- NIST SP 800-63B: мин. 8 символов, без спецсимволов

## Out of Scope
- MFA (TOTP) — отдельный план
- Passkeys/WebAuthn — отдельный план
- Multi-tenancy — не нужно на старте
- OAuth2 provider (мы только client)

# Part 06: Social Login

- **Status**: done
- **Dependencies**: 03-auth-endpoints, 04-auth-middleware
- **Parallel**: with 07-rbac
- **Delegatable**: yes
- **Size**: M
- **Branch**: feat/auth-social-login

## Goal
Реализовать OAuth2 social login через Google и Apple с account linking.

## Files Affected
- internal/application/commands/social_login.go
- internal/application/ports/oauth_port.go
- internal/infrastructure/auth/google_oauth.go
- internal/infrastructure/auth/apple_oauth.go
- internal/infrastructure/http/handlers/auth_handler.go (extend)
- internal/config/config.go (OAuth credentials)

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | OAuth port (interface) | done |
| 02 | Google OAuth2 adapter (golang.org/x/oauth2) | done |
| 03 | Apple Sign In adapter | done |
| 04 | Social login command (create/link account) | done |
| 05 | HTTP handlers (GET /auth/{provider}, callback) | done |

## Notes
- Flow: redirect → provider → callback → exchange code → get profile → create/link user → issue tokens
- Account linking: если email совпадает с existing user → линковать, не создавать дубликат
- Apple Sign In: id_token validation, name только при первом входе
- Config: client_id, client_secret, redirect_url из env

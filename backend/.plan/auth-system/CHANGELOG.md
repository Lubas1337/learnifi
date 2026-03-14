# Changelog

## v1.0.0 — 2026-03-13
### Part 05: Email Verification & Recovery — done
- EmailSender port + LogEmailSender adapter (заглушка для разработки)
- VerificationToken entity + repository + PostgreSQL persistence
- SendVerificationHandler, VerifyEmailHandler (non-blocking verification)
- ForgotPasswordHandler (не раскрывает существование аккаунта)
- ResetPasswordHandler (revoke all sessions после смены пароля)
- Migration: verification_tokens table
- HTTP endpoints: /auth/verify-email, /auth/forgot-password, /auth/reset-password

### Part 06: Social Login — done
- OAuthProvider port (AuthURL, Exchange)
- Google OAuth2 adapter (golang.org/x/oauth2)
- Apple Sign In adapter (id_token decoding)
- SocialLoginHandler (create/link account)
- OAuthConfig в config (env: GOOGLE_CLIENT_ID, etc.)
- HTTP endpoints: GET /auth/{provider}, /auth/{provider}/callback

### Part 07: RBAC — done
- Authorizer port (Enforce, AddPolicy, RemovePolicy)
- CasbinEnforcer adapter (casbin/v2)
- RBAC model (configs/rbac_model.conf) + default policies
- RequirePermission middleware
- Default roles: admin (users/chat CRUD), user (chat/profile RW)

## v0.4.0 — 2026-03-13
### Part 03: Auth Endpoints — done
- Commands: RegisterUser, LoginUser, LogoutUser (application layer)
- HTTP handler: POST /auth/register, /auth/login, /auth/refresh, /auth/logout
- Error mapping: domain errors → HTTP status codes
- Refresh token format: <session_id>.<opaque_token>

### Part 04: Auth Middleware — done
- JWT validation middleware: Bearer token → ctx(user_id, role)
- Auth-specific rate limiting: register 3/min, login 5/min, refresh 10/min
- Router updated: /auth/* public routes + protected /auth/logout
- /api/v1/* now requires auth middleware
- DI container wired: initAuth() creates full auth dependency graph

## v0.2.0 — 2026-03-13
### Part 02: Token Service — done
- TokenService port: Claims, GenerateAccessToken, ValidateAccessToken, GenerateRefreshToken
- PasswordHasher port: Hash, Verify
- JWT service: golang-jwt/jwt v5, HS256, configurable TTL
- Argon2id hasher: configurable memory/iterations/parallelism
- User + Session PostgreSQL repositories (pgx/v5)
- Migration: users + sessions tables with indexes
- Token rotation commands: IssueTokensHandler, RefreshTokensHandler
- Reuse detection: revoke entire token family on reuse

## v0.1.0 — 2026-03-13
### Part 01: Foundation — done
- Domain entities: User, Session, Credentials (value object), TokenPair
- Repository interfaces: UserRepository, SessionRepository
- Auth domain service: Register, Authenticate, GetUser
- Domain events: UserRegistered, UserLoggedIn, UserLoggedOut, TokenRefreshed
- Auth config: JWT secret, TTLs, Argon2 params (env overrides)

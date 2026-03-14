# 001 — Системы авторизации и регистрации

**Дата:** 2026-03-12
**Статус:** completed
**Вопрос:** Какие современные практики, библиотеки и UX-паттерны использовать для авторизации и регистрации в Go backend?

---

## Контекст

Go backend с hexagonal architecture, PostgreSQL, мобильное + веб-приложение. Нужен надёжный, масштабируемый auth с хорошим UX.

---

## 1. Подходы к аутентификации (2025-2026)

### Рекомендация: Hybrid (JWT + Opaque Refresh Token)

| Подход | Плюсы | Минусы | Когда |
|--------|-------|--------|-------|
| **Session-based** | Простота, revocation из коробки | Stateful, не масштабируется без sticky sessions | Монолиты, SSR |
| **JWT-only** | Stateless, микросервисы | Нет revocation без blacklist | API-first, если revocation не критична |
| **Hybrid (рекомендуется)** | Stateless access + revocable refresh | Чуть сложнее | API + мобилка + веб |

**Рекомендуемая схема:**
- **Access token**: JWT, 15-30 мин, stateless верификация
- **Refresh token**: Opaque, 14 дней, хранится в PostgreSQL
- **Blacklist**: Redis для revoked access tokens (TTL = время жизни токена)
- **Token rotation**: При каждом refresh выпускается новая пара, старый refresh инвалидируется

### Passwordless подходы

| Метод | Готовность | Рекомендация |
|-------|-----------|--------------|
| **Passkeys/WebAuthn** | Production-ready (15B+ аккаунтов глобально) | Предлагать как primary, fallback на пароль |
| **Magic Links** | Зрелый | Хорош для consumer apps, не для частого входа |
| **SMS OTP** | Зрелый, но небезопасный | Только как 2FA fallback, не как primary |
| **TOTP** | Стандарт индустрии | Обязателен как MFA опция |

---

## 2. Go библиотеки

### Рекомендуемый стек

| Категория | Библиотека | Stars | Почему |
|-----------|-----------|-------|--------|
| **JWT** | `golang-jwt/jwt` v5 | 8.9K | Де-факто стандарт, 73K dependents, активный |
| **Sessions** | `alexedwards/scs` | 2.5K | OWASP-compliant, PostgreSQL store из коробки |
| **OAuth2 client** | `golang.org/x/oauth2` | official | Стандартная библиотека для social login |
| **Passkeys** | `go-webauthn/webauthn` | 1.2K | Единственная зрелая Go-библиотека для WebAuthn |
| **RBAC** | `casbin` | 19.9K | Простой RBAC/ABAC, модели в файлах |
| **ReBAC (Zanzibar)** | `OpenFGA` | 4.9K | Для сложных permission-моделей |
| **Hashing** | `golang.org/x/crypto/bcrypt` или `argon2id` | stdlib | Argon2id предпочтительнее (OWASP 2025) |

### JWT: golang-jwt/jwt v5
```go
// Создание
token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
    "sub": userID,
    "exp": time.Now().Add(15 * time.Minute).Unix(),
    "role": "user",
})
signed, _ := token.SignedString([]byte(secret))

// Верификация
token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
    return []byte(secret), nil
})
```

### Альтернативы рассмотренные и отклонённые

| Библиотека | Почему нет |
|-----------|-----------|
| `lestrrat-go/jwx` | Мощнее, но overengineering для типичного auth |
| `gorilla/sessions` | Archived (gorilla в maintenance mode) |
| `ory/fosite` | Слишком low-level, если не строишь OAuth2 provider |

---

## 3. Auth Frameworks (self-hosted)

### Ory Kratos (рекомендуется для headless)
- **Stars:** 13.5K | **Язык:** Go | **Лицензия:** Apache 2.0
- Headless identity management — только API, ты строишь свой UI
- Flows: registration, login, recovery, verification, settings
- Passwordless, social login, MFA из коробки
- **Плюсы:** Идеально для hexagonal arch (не навязывает UI), Go-native, зрелый
- **Минусы:** Крутая кривая обучения, документация местами слабая
- **Когда:** Нужен полный контроль над UX, headless backend

### ZITADEL
- **Stars:** 13.2K | **Язык:** Go | **Лицензия:** Apache 2.0
- Полный IAM с UI из коробки (login, consent, account management)
- OIDC provider, multi-tenancy, audit logs
- **Плюсы:** Всё из коробки, event-sourced, multi-tenant
- **Минусы:** Тяжелее, больше overhead, меньше контроля над UX
- **Когда:** Нужен полный IAM решение, B2B SaaS

### Сравнение

| | Kratos | ZITADEL | Casdoor | SuperTokens |
|--|--------|---------|---------|-------------|
| UI из коробки | Нет (headless) | Да | Да | Да |
| Go-native | Да | Да | Да | Node.js |
| MFA | Да | Да | Частично | Да |
| Multi-tenant | Нет (через workaround) | Да | Да | Нет |
| Hexagonal fit | Отличный | Средний | Средний | Слабый |

---

## 4. Managed Auth Services (BaaS)

| Сервис | Бесплатно | Цена | Vendor Lock-in | Для Go |
|--------|----------|------|----------------|--------|
| **Supabase Auth** | 50K MAU | $25/mo далее | Средний (GoTrue) | Хорошо (REST API) |
| **Firebase Auth** | Неограниченно (базовый) | По звонкам/SMS | Высокий | SDK есть |
| **Auth0** | 7.5K MAU | $35/mo далее | Высокий | SDK есть |
| **Clerk** | 10K MAU | $25/mo далее | Высокий | REST API |
| **AWS Cognito** | 50K MAU | $0.0055/MAU далее | Очень высокий | SDK есть |

**Рекомендация:** Для self-hosted Go backend BaaS не нужен. Если выбирать — Supabase Auth (GoTrue на Go, лучшая цена).

---

## 5. UX лучшие практики

### Social Login (обязательный минимум)
1. **Google** — обязательно (покрывает ~70% пользователей)
2. **Apple** — обязательно для iOS (Apple требует если есть social login)
3. **GitHub** — если dev-аудитория

### Регистрация
- **Progressive profiling** > полная форма: email/phone + пароль на первом шаге, остальное позже
- Минимум полей: email + пароль (или social login)
- Email verification — не блокирующая (разрешить базовый доступ до верификации)
- **NIST 2025:** минимум 8 символов, без требований к спецсимволам, проверка по leaked passwords DB

### Вход
- Email/phone + пароль (classic)
- Social login кнопки сверху, разделитель "или", форма ниже
- "Remember me" — по умолчанию включён (30 дней refresh token)
- Device trust — после MFA на устройстве, не спрашивать MFA 30 дней

### Восстановление аккаунта
- Email-based recovery link (expires 1h)
- Не раскрывать существование аккаунта ("if account exists, we sent...")
- Recovery codes при включении MFA

### Onboarding
```
1. Sign Up (email + password / social)
2. Email verification (non-blocking)
3. Profile completion (progressive, 2-3 шага)
4. Feature tour (optional, dismissable)
```

---

## 6. Архитектура для Hexagonal

### Встроенный модуль (рекомендация для старта)

```
internal/
├── domain/
│   ├── entities/
│   │   ├── user.go              # User aggregate
│   │   ├── session.go           # Session entity
│   │   └── credentials.go       # Value objects
│   ├── repositories/
│   │   ├── user_repository.go   # UserRepository interface
│   │   └── session_repository.go
│   ├── services/
│   │   └── auth_service.go      # Domain logic (validate password, etc.)
│   └── events/
│       ├── user_registered.go
│       └── user_logged_in.go
├── application/
│   ├── commands/
│   │   ├── register_user.go
│   │   ├── login_user.go
│   │   ├── refresh_token.go
│   │   └── logout_user.go
│   ├── queries/
│   │   └── get_current_user.go
│   └── ports/
│       ├── auth_port.go         # Primary port
│       └── token_port.go        # Secondary port
├── infrastructure/
│   ├── auth/
│   │   ├── jwt_service.go       # JWT generation/validation
│   │   ├── password_hasher.go   # Argon2id
│   │   └── oauth_provider.go    # Social login adapter
│   ├── persistence/
│   │   ├── user_postgres.go
│   │   └── session_postgres.go
│   └── http/
│       ├── handlers/
│       │   └── auth_handler.go  # HTTP endpoints
│       └── middleware/
│           └── auth_middleware.go # JWT validation middleware
```

### Ключевые порты

```go
// domain/repositories/user_repository.go
type UserRepository interface {
    FindByID(ctx context.Context, id uuid.UUID) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
    Create(ctx context.Context, user *User) error
}

// application/ports/token_port.go
type TokenService interface {
    GenerateAccessToken(userID uuid.UUID, role string) (string, error)
    GenerateRefreshToken(userID uuid.UUID) (string, error)
    ValidateAccessToken(token string) (*Claims, error)
    RevokeRefreshToken(ctx context.Context, token string) error
}

// application/ports/auth_port.go
type PasswordHasher interface {
    Hash(password string) (string, error)
    Verify(password, hash string) error
}
```

### Token Rotation с Reuse Detection

```
Client          Backend           DB
  |-- refresh ------>|               |
  |                  |-- find token ->|
  |                  |<- token found -|
  |                  |-- create new --|
  |                  |-- invalidate --|
  |<-- new pair -----|   old token    |

// Reuse detection:
// Если refresh token уже использован -> кто-то украл токен
// -> инвалидировать ВСЮ token family (все refresh tokens пользователя)
```

### Rate Limiting (обязательно с первого дня)

| Endpoint | Лимит | Окно |
|----------|-------|------|
| POST /auth/login | 5 req | 1 min (per IP) |
| POST /auth/register | 3 req | 1 min (per IP) |
| POST /auth/refresh | 10 req | 1 min (per user) |
| POST /auth/forgot-password | 3 req | 15 min (per email) |

---

## 7. Рекомендуемый порядок реализации

| Фаза | Что | Приоритет |
|------|-----|-----------|
| 1 | Email + password регистрация/вход (JWT + refresh) | Must |
| 2 | Email verification | Must |
| 3 | Password recovery | Must |
| 4 | Social login (Google, Apple) | Should |
| 5 | RBAC (casbin) | Should |
| 6 | MFA (TOTP) | Should |
| 7 | Passkeys/WebAuthn | Nice |
| 8 | Device trust, session management UI | Nice |

---

## Решение

**Рекомендуемый подход:**
1. **Встроенный auth модуль** (не микросервис) с чёткими портами — легко вынести позже
2. **Hybrid tokens**: JWT access (15 min) + opaque refresh (14 days) в PostgreSQL
3. **Стек**: `golang-jwt/jwt` v5 + `argon2id` + `golang.org/x/oauth2`
4. **UX**: Social login (Google + Apple) + email/password, progressive profiling
5. **Security**: Rate limiting, token rotation с reuse detection, bcrypt/argon2id

**Альтернатива если нужен полный IAM:** Ory Kratos (headless, Go-native, отлично вписывается в hexagonal).

---

## Ссылки

- [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
- [NIST SP 800-63B Digital Identity Guidelines](https://pages.nist.gov/800-63-3/sp800-63b.html)
- [golang-jwt/jwt](https://github.com/golang-jwt/jwt)
- [alexedwards/scs](https://github.com/alexedwards/scs)
- [go-webauthn/webauthn](https://github.com/go-webauthn/webauthn)
- [Ory Kratos](https://github.com/ory/kratos)
- [ZITADEL](https://github.com/zitadel/zitadel)
- [OpenFGA](https://github.com/openfga/openfga)
- [casbin](https://github.com/casbin/casbin)

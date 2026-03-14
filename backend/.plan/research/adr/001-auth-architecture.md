# ADR-001: Архитектура авторизации и регистрации

**Дата:** 2026-03-12
**Статус:** accepted
**Research:** [001-auth-systems.md](../001-auth-systems.md)

---

## Контекст

Нужна система авторизации и регистрации для Go backend (hexagonal architecture, PostgreSQL). Приложение — мобильное + веб. Требования: хороший UX, безопасность, масштабируемость, возможность расширения (MFA, social login, passkeys).

---

## Решение

### 1. Архитектура: встроенный модуль с портами

Auth реализуется как модуль внутри монолита с чёткими интерфейсами (портами), а не как отдельный микросервис.

**Почему:** На старте микросервис auth — преждевременная оптимизация. Порты позволяют вынести в отдельный сервис позже без рефакторинга бизнес-логики.

### 2. Токены: Hybrid (JWT access + opaque refresh)

| Параметр | Значение |
|----------|----------|
| Access token | JWT, HS256, TTL 15 мин |
| Refresh token | Opaque (crypto/rand), TTL 14 дней, хранится в PostgreSQL |
| Token rotation | При каждом refresh — новая пара, старый refresh инвалидируется |
| Reuse detection | Повторное использование refresh → инвалидация всей token family |
| Blacklist | Redis, TTL = оставшееся время жизни access token |

**Почему:** JWT access — stateless верификация на каждом запросе без похода в БД. Opaque refresh — полный контроль над revocation. Rotation + reuse detection защищают от кражи токенов.

### 3. Go стек

| Компонент | Библиотека | Версия |
|-----------|-----------|--------|
| JWT | `github.com/golang-jwt/jwt/v5` | v5.x |
| Password hashing | `golang.org/x/crypto` (argon2id) | latest |
| OAuth2 client | `golang.org/x/oauth2` | latest |
| RBAC | `github.com/casbin/casbin/v2` | v2.x |
| Validation | `github.com/go-playground/validator/v10` | v10.x |

**Почему:**
- `golang-jwt` — де-факто стандарт (8.9K stars, 73K dependents), стабильный API
- `argon2id` — рекомендация OWASP 2025 (лучше bcrypt по устойчивости к GPU/ASIC атакам)
- `casbin` — гибкий RBAC/ABAC, модели в файлах, 19.9K stars
- Отклонено: `lestrrat-go/jwx` (overengineering), `gorilla/sessions` (archived), `ory/fosite` (слишком low-level)

### 4. UX стратегия

**Регистрация:**
- Progressive profiling: шаг 1 — email + пароль (или social login), остальное позже
- Social login: Google (обязательно) + Apple (обязательно для iOS)
- Email verification — non-blocking (базовый доступ до подтверждения)
- Пароль: мин. 8 символов, без требований к спецсимволам, проверка по HaveIBeenPwned (NIST SP 800-63B)

**Вход:**
- Social login кнопки сверху, разделитель, email/password форма ниже
- "Remember me" включён по умолчанию (14 дней refresh)
- Вход по email или phone

**Восстановление:**
- Email recovery link (expires 1h)
- Не раскрывать существование аккаунта в ответах

### 5. Security с первого дня

| Мера | Реализация |
|------|-----------|
| Rate limiting | Sliding window, Redis. Login: 5/min, Register: 3/min |
| Password hashing | Argon2id (memory=64MB, iterations=3, parallelism=4) |
| HTTPS only | Strict-Transport-Security, secure cookies |
| CORS | Whitelist origins |
| Input validation | validator/v10 на всех входах |

### 6. Порядок реализации

| Фаза | Scope | Приоритет |
|------|-------|-----------|
| 1 | Email/password register + login, JWT + refresh, middleware | P0 |
| 2 | Email verification, password recovery | P0 |
| 3 | Social login (Google, Apple) | P1 |
| 4 | RBAC (casbin) | P1 |
| 5 | MFA (TOTP) | P2 |
| 6 | Passkeys/WebAuthn | P2 |

---

## Последствия

**Положительные:**
- Чистая архитектура — auth за портами, легко тестировать и заменять
- Hybrid tokens — баланс между stateless и контролем
- Argon2id — защита от современных атак на пароли
- Progressive UX — минимум friction при регистрации

**Отрицательные:**
- Нужен Redis для blacklist и rate limiting (дополнительная инфраструктура)
- Token rotation усложняет клиентскую логику (нужен interceptor для refresh)
- Argon2id медленнее bcrypt (by design, но нагрузка на CPU при массовых регистрациях)

**Риски:**
- Без MFA на старте — уязвимость к credential stuffing → митигация: rate limiting + проверка leaked passwords
- Без passkeys на старте — не критично, но стоит заложить в интерфейсы

---

## Альтернативы рассмотренные

| Альтернатива | Почему отклонена |
|-------------|-----------------|
| Ory Kratos (headless IAM) | Хороший вариант, но overhead на старте. Пересмотреть при росте до 100K+ пользователей |
| ZITADEL (full IAM) | Слишком тяжёлый, забирает контроль над UX |
| BaaS (Supabase Auth, Auth0) | Vendor lock-in, не вписывается в self-hosted hexagonal подход |
| Session-based only | Не масштабируется для mobile + microservices |
| JWT-only (без refresh) | Нет revocation, небезопасно |

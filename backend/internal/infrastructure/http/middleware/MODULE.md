# Middleware

## Назначение
HTTP middleware chain для chi router — безопасность, логирование, rate limiting.

## Порядок выполнения (критично!)

Middleware применяется в router.go в строгом порядке. Запрос проходит сверху вниз, ответ — снизу вверх:

```
Request → Recovery → RequestID → Logger → CORS → RateLimit → Handler
Response ← Recovery ← RequestID ← Logger ← CORS ← RateLimit ← Handler
```

| # | Middleware | Почему на этом месте |
|---|-----------|---------------------|
| 1 | **Recovery** | Ловит паники из всех нижестоящих слоёв, должен быть самым внешним |
| 2 | **RequestID** | Генерирует ID до логгера, чтобы все логи содержали request_id |
| 3 | **Logger** | Логирует request/response с request_id из контекста |
| 4 | **CORS** | Обрабатывает preflight до rate limiter, чтобы OPTIONS не тратил лимит |
| 5 | **RateLimit** | Последний — защищает только реальные запросы к handlers |

## Файлы

| Файл | Что делает |
|------|-----------|
| `recovery.go` | Перехват panic + stack trace в лог, ответ 500 |
| `request_id.go` | UUID v4 из заголовка X-Request-ID или генерация нового |
| `context.go` | Хелперы для хранения request_id в context |
| `logger.go` | slog-запись method, path, status, duration, request_id |
| `cors.go` | go-chi/cors, разрешает все origins (настроить для prod) |
| `ratelimit.go` | Per-IP rate limiting через golang.org/x/time/rate |
| `otel.go` | Обёртка otelhttp для distributed tracing |

## Rate Limiter — известные ограничения

Текущая реализация хранит `map[ip]*rate.Limiter` в памяти:
- Нет TTL/cleanup — при большом количестве уникальных IP будет расти память
- Per-instance — не работает за балансером с несколькими репликами
- Ключ `RemoteAddr` — за reverse proxy нужно использовать X-Forwarded-For

Для production: рассмотреть Redis-based rate limiting или middleware с cleanup goroutine.

## Расширение

Добавить новый middleware:
1. Создай файл `<name>.go` в этом пакете
2. Сигнатура: `func Name(...) func(http.Handler) http.Handler`
3. Добавь в цепочку в `router.go` в правильную позицию
4. Если нужен контекст — добавь хелперы в `context.go`

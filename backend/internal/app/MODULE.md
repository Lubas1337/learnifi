# App Container (DI)

## Назначение
Dependency Injection контейнер — единственное место, где создаются и связываются все зависимости приложения.

## Как работает

```
NewContainer(ctx, cfg, logger)
    ├─ persistence.NewPostgresPool()   → pool
    ├─ persistence.NewRedisClient()    → redisClient
    ├─ messaging.NewNATSConnection()   → nc, js
    ├─ *HealthChecker adapters         → pgHealth, redisHealth, natsHealth
    ├─ queries.NewCheckHealthHandler() → checkHealthHandler
    └─ handlers.NewHealthHandler()     → healthHandler
```

## Решения и trade-offs

**Manual DI vs wire/fx**: выбран ручной DI — проще для отладки, нет магии кодогенерации, compile-time safety. Trade-off: при росте числа зависимостей NewContainer() будет разрастаться.

**Cleanup при ошибке инициализации**: если Redis не поднялся — Pool уже закрывается вручную. Порядок cleanup обратный порядку инициализации (NATS → Redis → Postgres).

**Close() с nil-checks**: защита от partial initialization — если контейнер создан частично (ошибка на середине), Close() не паникует.

## Расширение

Добавить новую зависимость:
1. Добавь поле в `Container` struct
2. Инициализируй в `NewContainer()` после существующих зависимостей
3. Добавь cleanup в `Close()` (в обратном порядке)
4. При ошибке инициализации — закрой все уже созданные ресурсы выше

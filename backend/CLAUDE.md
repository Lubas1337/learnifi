# Go Backend

## Overview
Go backend template — шаблон для enterprise-сервисов на Go. Hexagonal architecture (Ports & Adapters), event-driven, CQRS-ready. Проект-шаблон для быстрого старта новых сервисов.

## CRITICAL RULES
1. **NEVER commit/stage без явного запроса** — жди явной просьбы пользователя
2. **NEVER добавляй AI-подписи в код** — никаких AI-комментариев в исходниках
3. **NEVER запускай деструктивные git-команды** без подтверждения (`--amend`, `reset --hard`, `push --force`)
4. **Domain NEVER импортирует infrastructure** — зависимости только внутрь (domain <- application <- infrastructure)
5. **NEVER используй глобальные переменные** — только dependency injection
6. **ALWAYS читай файл целиком перед изменением** — не угадывай поведение кода

## Progressive Disclosure
Инструкции организованы в 3 уровня — используй нужный:

| Уровень | Где | Когда |
|---------|-----|-------|
| **L1: CLAUDE.md** | Этот файл | Загружается всегда — критичные правила и паттерны |
| **L2: Rules** | `.claude/rules/golang/` | Активируются при работе с `*.go` файлами |
| **L3: Skills** | `.claude/skills/` | Auto-activate по контексту (стиль, паттерны, линтинг) |

При сомнениях — проверь L2/L3 перед написанием кода.

## Development Workflow
Порядок работы при реализации фич:

1. **Understand** — прочитай все затрагиваемые файлы целиком
2. **Plan** — для задач 3+ файлов используй `/gsd:plan-phase`; для мелких правок — `/gsd:quick`
3. **Research** — `gh search code` и package registries перед написанием нового кода
4. **TDD** — RED: напиши тест → GREEN: минимальная реализация → REFACTOR
5. **Review** — запусти `/go-review` после написания кода
6. **Verify** — `make lint && make test` перед коммитом
7. **Commit** — только по явному запросу пользователя

Для отладки: `/gsd:debug` — систематический debug с persistent state.
Для ошибок сборки: `/go-build` — инкрементальное исправление.

## Lightweight Planning (.plan/)

Лёгкая система планирования с мульти-планами, research, ADR и отслеживанием прогресса.

> Плагин: `claude plugin marketplace add Lubas1337/claude-plan && claude plugin install claude-plan`

### Когда что использовать

| Ситуация | Инструмент |
|----------|-----------|
| Быстрая правка, 1-2 файла | Прямое редактирование или `/gsd:quick` |
| Средний проект, 3-10 частей | **`.plan/`** — `/plan-init` |
| Большой проект, 10+ фаз, research-heavy | `/gsd:new-project` |
| Эфемерный план на одну сессию | `/plan` (plan mode) |

### Команды

| Команда | Что делает |
|---------|------------|
| `/plan-init` | Создаёт `.plan/<name>/`, MASTER.md, части |
| `/plan-status` | Генерирует STATUS.md, показывает прогресс |
| `/plan-next` | Берёт следующую ready часть, выполняет задачи |
| `/plan-add-part` | Добавляет часть с META.md и задачами |
| `/plan-research` | Создаёт research note или ADR (`--adr`) |
| `/plan-done` | Помечает часть done, каскадно blocked→ready, CHANGELOG |
| `/plan-list` | Показывает все планы с прогрессом |

### Параллельность через worktrees

Части с разными `Files Affected` и all deps `done` можно выполнять параллельно через git worktrees. `/plan-next` автоматически предложит это.

## Stack
- **Go**: 1.22+ (проверь `go version`)
- **HTTP**: `net/http` + chi/gin
- **DB**: pgx/v5 (PostgreSQL)
- **Cache**: go-redis/v9
- **Messaging**: kafka-go / NATS
- **Observability**: slog + OpenTelemetry
- **Validation**: go-playground/validator/v10
- **Linting**: golangci-lint

Prerequisites: Go 1.22+, golangci-lint, Docker (для интеграционных тестов).

## Project Structure
```
cmd/
├── api/main.go              # HTTP/gRPC entrypoint
├── worker/main.go           # Background workers
└── cli/main.go              # CLI tools
internal/
├── domain/                  # Бизнес-логика (без внешних зависимостей)
│   ├── entities/            # Агрегаты, value objects
│   ├── repositories/        # Интерфейсы (порты)
│   ├── services/            # Доменные сервисы
│   └── events/              # Доменные события
├── application/             # Use cases, оркестрация
│   ├── ports/               # Primary/secondary порты
│   ├── commands/            # CQRS команды
│   ├── queries/             # CQRS запросы
│   └── handlers/            # Обработчики событий
├── infrastructure/          # Адаптеры (реализации портов)
│   ├── persistence/         # PostgreSQL, Redis
│   ├── messaging/           # Kafka, NATS
│   ├── http/                # HTTP handlers
│   ├── grpc/                # gRPC servers
│   └── external/            # Внешние API
└── config/                  # DI-контейнер, конфигурация
pkg/                         # Публичные библиотеки
migrations/                  # SQL миграции (goose/golang-migrate)
deployments/                 # K8s, Docker, Terraform
api/
├── proto/                   # Protobuf
└── openapi/                 # OpenAPI 3.1 спецификации
```

## Architecture (Hexagonal)
- **Domain** — чистая бизнес-логика, zero external deps
- **Application** — use cases, зависит только от domain interfaces
- **Infrastructure** — адаптеры, реализует порты domain/application
- Interfaces определяются **там, где используются**, не где реализуются

## Go Patterns & Conventions

### Error Handling
```go
if err != nil {
    return fmt.Errorf("create user %s: %w", name, err) // всегда %w, не %v
}
var ErrNotFound = errors.New("not found") // sentinel errors для domain
if errors.Is(err, ErrNotFound) { ... }    // проверка через errors.Is/As
```
Никогда `panic` в library code. Никогда не глотай ошибки.

### Interfaces & DI
```go
type UserRepository interface { // accept interfaces, return structs
    FindByID(ctx context.Context, id uuid.UUID) (*User, error)
}
func NewUserService(repo UserRepository) *UserService { // constructor injection
    return &UserService{repo: repo}
}
func NewServer(opts ...Option) *Server { ... } // functional options
```
Интерфейсы 1-3 метода, определяются у потребителя.

### Concurrency
```go
func (s *Service) Process(ctx context.Context, id string) error { // ctx первый
    g, ctx := errgroup.WithContext(ctx)
    g.Go(func() error { return s.step1(ctx) })
    g.Go(func() error { return s.step2(ctx) })
    return g.Wait()
}
// select с ctx.Done() в циклах
for {
    select {
    case <-ctx.Done(): return ctx.Err()
    case item := <-ch: process(item)
    }
}
```

### Testing
```go
tests := []struct { // table-driven tests с subtests
    name string; input string; want string; wantErr bool
}{
    {"valid", "abc", "ABC", false},
    {"empty", "", "", true},
}
for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) { ... })
}
```
`go test -race ./...` обязательно. Моки через интерфейсы, не reflection.

### Configuration & Logging
```go
type Config struct { // 12-factor: env vars -> config struct
    Port   int    `env:"PORT" envDefault:"8080"`
    DBHost string `env:"DB_HOST,required"`
}
logger := slog.With("request_id", rid) // slog + structured fields
logger.Info("order created", "order_id", orderID)
```

## Commands
```bash
make tech-check      # Проверка версий Go, lint, deps
make lint            # golangci-lint run ./...
make test            # go test -race -cover ./...
make build           # CGO_ENABLED=0 go build
make security-check  # govulncheck + gosec
make generate        # go generate ./...
make tidy            # go mod tidy && go mod verify
```

## Verification
Перед коммитом обязательно:
1. `make lint` — без ошибок
2. `make test` — все тесты зелёные, coverage 80%+
3. `go vet ./...` — без warnings
4. Проверь что domain не импортирует infrastructure
5. Нет hardcoded secrets, нет TODO без issue

## Module Documentation

### doc.go (обязательно для каждого пакета)
При создании нового пакета в `internal/` или `pkg/`:
1. Добавь `doc.go` с `// Package xxx provides...`
2. Экспортированные типы — godoc-комментарии
3. Интерфейсы — описание контракта и ошибок
4. Примеры в `example_test.go` для сложных API

### MODULE.md (создавай при необходимости)
Создавай `MODULE.md` в директории пакета когда:
- **Сложная логика** — пакет содержит нетривиальный алгоритм, конечный автомат, или бизнес-правила с edge cases
- **Архитектурное решение** — выбор паттерна, trade-offs, почему именно так (middleware chain order, error strategy, DI wiring)
- **Несколько связанных файлов** — пакет из 3+ файлов с неочевидными связями между ними
- **Внешние зависимости** — интеграция с внешним сервисом, протокол взаимодействия, retry/fallback стратегия
- **Конфигурация** — env vars, дефолты, валидация, примеры значений

Формат MODULE.md:
```markdown
# <Package Name>

## Назначение
Одно предложение — что делает этот модуль.

## Архитектура / Как работает
Ключевые типы, flow данных, диаграммы если нужно.

## Решения и trade-offs
Почему выбран этот подход, какие альтернативы рассматривались.

## Зависимости
Внешние пакеты, env vars, другие internal-пакеты.

## Расширение
Как добавить новый X (handler, checker, adapter).
```

НЕ создавай MODULE.md для:
- Тривиальных пакетов с 1-2 файлами и очевидной логикой
- Пакетов где `doc.go` достаточно
- Повторения того, что уже в коде или `doc.go`

## Context Management
- `/clear` — при приближении к лимиту контекста
- `/checkpoint` — сохранение прогресса при длинных задачах
- `/save-session` — перед завершением работы
- `/gsd:pause-work` — если задача не завершена

## Anti-Patterns (Запрещено)
- DB-вызовы из HTTP handlers напрямую -> через application layer
- Бизнес-логика в infrastructure адаптерах -> только в domain/services
- N+1 запросы -> batch operations / dataloader
- `panic` вместо error return -> только в main/init
- Блокирующие channel-операции без `select` -> всегда с timeout/ctx

## Common Mistakes
**Over-Engineering**: Три одинаковые строки лучше преждевременной абстракции. Не добавляй сверх запрошенного.
**Ignoring Context**: Проверяй `<-ctx.Done()` в длинных операциях. Пропагируй context через всю цепочку.
**Wrong Error Wrapping**: `fmt.Errorf("...: %w", err)` — не `%v`, не `%s`. Sentinel errors через `errors.New`.
**Interface Pollution**: Не создавай интерфейс без второго потребителя. Определяется у потребителя, не у реализации.
**Goroutine Leaks**: Каждая горутина должна завершаться. `errgroup` предпочтительнее голых `go func()`.

---

**Детальные гайды** -> `.claude/rules/golang/` (L2) и `.claude/skills/` (L3).

# Providers

## Назначение
LLM провайдеры и Registry для их динамической регистрации и создания по имени из конфигурации.

## Архитектура

```
Registry (registry.go)
├── Register(name, factory) — регистрирует ProviderFactory
├── Create(name, cfg)       — создаёт провайдер по имени
│
├── "openrouter" → NewOpenRouterProvider (openrouter.go)
│                  └── OpenAICompatProvider (openai_compat.go)
└── "stub"       → NewStubProvider (stub.go)
```

**Registry** хранит `map[string]ProviderFactory` и pre-registers `openrouter` + `stub` в `NewRegistry()`.

**OpenAICompatProvider** — универсальный адаптер для любого OpenAI-совместимого API (Complete, CompleteStream, multimodal). OpenRouter — тонкая обёртка, задающая конфиг + заголовок `X-Title`.

**StubProvider** — фиксированные ответы без сети, для разработки и тестирования.

## Решения и trade-offs

**Registry вместо switch**: позволяет добавлять провайдеры без правки `ai/container.go`. Trade-off: лишний уровень индирекции, но switch не масштабируется.

**ProviderConfig как отдельный struct**: развязывает фабрику от `config.AIProviderConfig`. Фабрика не зависит от пакета `config`.

**Перезапись при Register**: последний вызов wins. Позволяет переопределять встроенные провайдеры в тестах.

## Расширение

Добавить новый провайдер:
1. Реализовать `ports.LLMProvider` (в этом пакете или внешнем)
2. Зарегистрировать в `NewRegistry()` или через `registry.Register("name", factory)` до вызова `NewContainer`
3. Добавить запись в `config.yaml` → `ai.providers`

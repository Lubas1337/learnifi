# Config

## Назначение
Загрузка конфигурации из environment variables с валидацией при старте (fail-fast).

## Environment Variables

### App
| Переменная | Default | Валидация | Описание |
|-----------|---------|-----------|----------|
| `APP_NAME` | `lubax` | — | Имя сервиса (баннер, метрики) |
| `APP_ENV` | `development` | — | Окружение: development/production |
| `LOG_LEVEL` | `info` | `oneof=debug info warn error` | Уровень логирования |
| `APP_PORT` | `8080` | `min=1,max=65535` | HTTP порт |

### PostgreSQL
| Переменная | Default | Валидация |
|-----------|---------|-----------|
| `POSTGRES_HOST` | `localhost` | — |
| `POSTGRES_PORT` | `5432` | `min=1,max=65535` |
| `POSTGRES_USER` | `postgres` | — |
| `POSTGRES_PASSWORD` | `postgres` | — |
| `POSTGRES_DB` | `lubax` | — |
| `POSTGRES_SSL_MODE` | `disable` | `oneof=disable require verify-ca verify-full` |
| `POSTGRES_MAX_CONNS` | `10` | `min=1,max=100` |

### Redis
| Переменная | Default | Валидация |
|-----------|---------|-----------|
| `REDIS_HOST` | `localhost` | — |
| `REDIS_PORT` | `6379` | `min=1,max=65535` |
| `REDIS_PASSWORD` | *(empty)* | — |
| `REDIS_DB` | `0` | `min=0,max=15` |

### NATS
| Переменная | Default |
|-----------|---------|
| `NATS_URL` | `nats://localhost:4222` |

### OpenTelemetry
| Переменная | Default | Описание |
|-----------|---------|----------|
| `OTEL_ENDPOINT` | *(empty)* | Пустой = telemetry отключена |
| `OTEL_SERVICE_NAME` | `lubax` | Имя сервиса в трейсах |

## Решения

**caarlos0/env + validator**: env парсит теги `env:`, validator проверяет через теги `validate:`. Два прохода: parse → validate. Альтернатива viper отвергнута — слишком тяжёлый для 12-factor.

**DSN() метод**: PostgresConfig собирает connection string из отдельных полей. Позволяет валидировать каждое поле отдельно, а не парсить DSN.

### AI (multi-provider)
| Переменная | Default | Описание |
|-----------|---------|----------|
| `AI_PROVIDER` | `stub` | Имя default провайдера из `ai.providers` |
| `AI_DEFAULT_MODEL` | `openai/gpt-4o` | Модель по умолчанию |
| `AI_MAX_TOKENS` | `4096` | Макс. токенов |
| `AI_TEMPERATURE` | `0.7` | Temperature |
| `AI_API_KEY` | — | Обновляет APIKey default провайдера в списке |
| `AI_BASE_URL` | — | Обновляет BaseURL default провайдера в списке |
| `AI_APP_TITLE` | — | Обновляет Extra["app_title"] default провайдера |

`AIConfig.Providers` — список `AIProviderConfig` с именем, ключом, URL и extra-параметрами. Env vars `AI_API_KEY`/`AI_BASE_URL`/`AI_APP_TITLE` обновляют только тот провайдер, чьё имя совпадает с `DefaultProvider`.

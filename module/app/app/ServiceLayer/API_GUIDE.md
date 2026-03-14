# API & Networking Guide

Описание формата работы с бэкендом, структуры запросов/ответов и правил расширения networking-слоя.

## Формат ответов бэкенда

Все эндпоинты возвращают **единый envelope-формат**:

```json
{
  "success": true,
  "data": { ... }
}
```

```json
{
  "success": false,
  "data": null,
  "error": "Human-readable error message"
}
```

| Поле | Тип | Описание |
|------|-----|----------|
| `success` | `Bool` | `true` — операция выполнена, `false` — ошибка |
| `data` | `T?` | Полезная нагрузка (nullable при ошибке) |
| `error` | `String?` | Сообщение об ошибке (nullable при успехе) |

### Swift-модель

```swift
struct APIResponse<T: Decodable>: Decodable {
    let success: Bool
    let data: T?
    let error: String?
}
```

> Сейчас `APIResponse` определён **приватно** внутри `HealthCheckService`. При добавлении второго сервиса — вынести в отдельный файл `APIResponse.swift` в `ServiceLayer/`.

## Конфигурация

**`APIConfig.swift`** — единственная точка входа для base URL:

```swift
enum APIConfig {
    #if DEBUG
    static let baseURL = URL(string: "http://localhost:8080")!
    #else
    static let baseURL = URL(string: "https://api.production.com")!
    #endif
}
```

- DEBUG → `localhost:8080`
- RELEASE → `api.production.com`

## Текущие эндпоинты

| Метод | Путь | Назначение | Модель ответа |
|-------|------|------------|---------------|
| `GET` | `/health/live` | Проверка доступности бэкенда | `HealthData { status: "alive" }` |

## Паттерн создания нового сервиса

При добавлении нового API-сервиса следовать паттерну:

```swift
// 1. Модель ответа (DTO)
struct UserProfile: Decodable {
    let id: String
    let name: String
    let email: String
}

// 2. Сервис
final class ProfileService {

    func fetchProfile(userId: String) async throws -> UserProfile {
        let url = APIConfig.baseURL.appendingPathComponent("users/\(userId)")
        var request = URLRequest(url: url)
        request.timeoutInterval = 10

        let (data, response) = try await URLSession.shared.data(for: request)

        guard let httpResponse = response as? HTTPURLResponse,
              httpResponse.statusCode == 200 else {
            throw APIError.invalidResponse
        }

        let apiResponse = try JSONDecoder().decode(APIResponse<UserProfile>.self, from: data)

        guard apiResponse.success, let profile = apiResponse.data else {
            throw APIError.serverError(apiResponse.error ?? "Unknown error")
        }

        return profile
    }
}
```

## Обработка ошибок

Текущий `HealthCheckService` глотает ошибки (возвращает `Bool`). Для новых сервисов использовать `throws`:

```swift
enum APIError: LocalizedError {
    case invalidResponse
    case serverError(String)
    case decodingFailed

    var errorDescription: String? {
        switch self {
        case .invalidResponse:
            return "Invalid server response"
        case .serverError(let message):
            return message
        case .decodingFailed:
            return "Failed to parse response"
        }
    }
}
```

> Создать `APIError.swift` при добавлении первого сервиса с `throws`.

## Правила

1. **Все ответы через `APIResponse<T>`** — не декодировать `data` напрямую, всегда проверять `success`
2. **Base URL только из `APIConfig`** — никогда не хардкодить URL в сервисах
3. **Timeout** — всегда задавать `request.timeoutInterval` (по умолчанию 10с, для health check — 5с)
4. **Один сервис — один файл** — `ProfileService.swift`, `AuthService.swift` и т.д.
5. **DTO рядом с сервисом** — если модель используется только одним сервисом, определять в том же файле. Если шарится — выносить в `Models/`
6. **`URLSession.shared`** — пока достаточно. При необходимости (auth headers, interceptors) — создать `APIClient` с кастомной `URLSessionConfiguration`

## Структура файлов (целевая)

```
ServiceLayer/
├── API_GUIDE.md              # Этот файл
├── APIConfig.swift           # Base URL
├── APIResponse.swift         # Общий envelope (вынести из HealthCheckService)
├── APIError.swift            # Общие ошибки API
├── HealthCheckService.swift  # Health check
├── KeychainService.swift     # Безопасное хранение токенов (Keychain)
├── Auth/
│   ├── AuthModels.swift      # DTO для auth endpoints
│   ├── AuthServiceProtocol.swift
│   ├── AuthService.swift     # Авторизация
│   └── OAuthService.swift    # OAuth (Apple, Google)
├── Networking/
│   ├── APIClient.swift       # Generic HTTP client
│   ├── APIEndpoint.swift     # Endpoint definition
│   └── APIError.swift        # Error types
└── ...Service.swift          # Другие сервисы
```

## Что НЕ реализовано (backlog)

- [ ] Auth headers / token management
- [ ] Retry logic с exponential backoff
- [ ] Request/response logging
- [ ] Общий `APIClient` с interceptors
- [ ] Cache policy

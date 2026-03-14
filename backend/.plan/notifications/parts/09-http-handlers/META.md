# Part 09: HTTP Handlers

- **Status**: done
- **Dependencies**: 05, 06
- **Parallel**: with 07
- **Delegatable**: yes
- **Size**: M
- **Agent**: auto
- **Branch**: feat/notification-api

## Goal
Реализовать REST API endpoints для нотификаций: отправка, листинг, чтение, управление preferences.

## Files Affected
- internal/notification/infrastructure/http/handlers/notification_handler.go
- internal/notification/infrastructure/http/handlers/notification_handler_test.go
- internal/notification/infrastructure/http/handlers/doc.go

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | NotificationHandler struct + constructor | todo |
| 02 | POST /notifications — отправка нотификации | todo |
| 03 | GET /notifications — листинг (paginated, filtered) | todo |
| 04 | GET /notifications/unread/count — количество непрочитанных | todo |
| 05 | PATCH /notifications/:id/read — пометить прочитанной | todo |
| 06 | GET /notifications/preferences — получить preferences | todo |
| 07 | PUT /notifications/preferences — обновить preferences | todo |
| 08 | Request/Response DTOs | todo |
| 09 | Error mapping (domain errors → HTTP status codes) | todo |
| 10 | doc.go | todo |
| 11 | Unit тесты | todo |

## Notes
- Все endpoints за Auth middleware (кроме webhook)
- Pagination: ?limit=20&offset=0
- Filters: ?channel=email&type=transactional&status=sent
- Error mapping: ErrNotFound→404, ErrInvalidInput→400, ErrChannelDisabled→422
- Response format: { data: ..., meta: { total, limit, offset } }
- Паттерн: аналог handlers/auth_handler.go
- Skill hint: api-design, backend-patterns

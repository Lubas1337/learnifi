# Part 02: Template Engine

- **Status**: done
- **Dependencies**: -
- **Parallel**: with 01, 04
- **Delegatable**: yes
- **Size**: M
- **Agent**: auto
- **Branch**: feat/notification-templates

## Goal
Реализовать TemplateRenderer с embedded HTML шаблонами, CSS inlining через go-premailer, и поддержкой переменных подстановки.

## Files Affected
- internal/notification/infrastructure/templates/renderer.go
- internal/notification/infrastructure/templates/templates.go (embed.FS)
- internal/notification/infrastructure/templates/embedded/base.html
- internal/notification/infrastructure/templates/embedded/welcome.html
- internal/notification/infrastructure/templates/embedded/verification.html
- internal/notification/infrastructure/templates/embedded/password_reset.html
- internal/notification/infrastructure/templates/embedded/notification.html
- internal/notification/infrastructure/templates/doc.go
- go.mod (добавить go-premailer)

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | Base HTML layout (responsive, email-safe) | done |
| 02 | Email шаблоны (welcome, verification, password_reset, generic) | done |
| 03 | embed.FS для embedded шаблонов | done |
| 04 | TemplateRenderer implementation (implements ports.TemplateRenderer) | done |
| 05 | CSS inlining через go-premailer | done |
| 06 | Text fallback генерация (strip HTML) | done |
| 07 | doc.go | done |
| 08 | Unit тесты для renderer | done |

## Notes
- `go get github.com/vanng822/go-premailer`
- html/template с FuncMap для переменных подстановки
- Base layout: responsive, dark mode support, email-client compatible
- Шаблоны наследуют base layout через template composition
- RenderedContent: Subject, HTML (после CSS inlining), Text (plain text fallback)
- Skill hint: backend-patterns

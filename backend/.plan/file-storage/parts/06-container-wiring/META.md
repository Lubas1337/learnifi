# 06 — Container & wiring

Status: blocked
Size: S
Deps: 01, 02, 03, 04, 05
Agent: none
Delegatable: no

## Description
StorageContainer + wiring в app/container.go и router.go.

## Tasks
1. Создать `internal/storage/container.go` — NewContainer(cfg, logger) → Container
2. Добавить StorageContainer в app/container.go
3. Добавить storage routes в router.go

## Files Affected
- internal/storage/container.go (new)
- internal/app/container.go
- internal/infrastructure/http/router.go

## Notes
- По образцу ai.NewContainer и notification.NewContainer
- Skill hint: go-senior-developer

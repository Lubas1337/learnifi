# Part 05: Container Wiring

- **Status**: done
- **Dependencies**: 02, 03, 04
- **Parallel**: -
- **Delegatable**: yes
- **Size**: S
- **Agent**: none
- **Branch**: feat/push-wiring

## Goal
Интеграция APNs provider, device handler и multi-channel consumer в notification container и router.

## Files Affected
- internal/notification/container.go (добавить APNs sender, device handler, multi-channel consumer)
- internal/infrastructure/http/router.go (добавить device routes)

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | Создать APNs sender через registry в container.go | todo |
| 02 | Создать multi-channel consumer с map senders | todo |
| 03 | Добавить device routes в router.go | todo |
| 04 | Build + vet | todo |

## Notes
- APNs sender создаётся если в config есть provider "apns" с заполненными полями
- Device routes: /api/v1/devices (POST, GET, DELETE) за Auth middleware
- Consumer получает map[Channel]NotificationSender: email→resend, push→apns
- Skill hint: go-senior-developer

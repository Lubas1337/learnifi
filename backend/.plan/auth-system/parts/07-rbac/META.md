# Part 07: RBAC

- **Status**: done
- **Dependencies**: 04-auth-middleware
- **Parallel**: with 06-social-login
- **Delegatable**: yes
- **Size**: M
- **Branch**: feat/auth-rbac

## Goal
Интегрировать casbin для role-based access control с permission middleware.

## Files Affected
- internal/application/ports/authorization_port.go
- internal/infrastructure/auth/casbin_enforcer.go
- internal/infrastructure/http/middleware/rbac_middleware.go
- configs/rbac_model.conf
- configs/rbac_policy.csv
- migrations/ (casbin rules table, optional)

## Tasks

| # | Task | Status |
|---|------|--------|
| 01 | Authorization port (interface) | done |
| 02 | Casbin enforcer adapter | done |
| 03 | RBAC model + default policies | done |
| 04 | Permission middleware (check role + resource + action) | done |
| 05 | Role management (via casbin AddPolicy/RemovePolicy) | done |

## Notes
- Модель: RBAC с resource-based permissions (role, resource, action)
- Default roles: admin, user, guest
- Policy storage: файл на старте, PostgreSQL adapter позже
- Middleware: после auth middleware, проверяет permission через casbin
- Ref: casbin (19.9K stars), поддерживает PostgreSQL adapter

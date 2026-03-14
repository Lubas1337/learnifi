# Domain Errors

## Назначение
Стратегия ошибок для domain layer — sentinel errors + обёртка с контекстом операции.

## Паттерн

```
Sentinel errors (ErrNotFound, ErrAlreadyExists, ...)
    ↓ оборачиваются через
DomainError{Op: "UserService.Create", Err: ErrAlreadyExists}
    ↓ проверяются через
errors.Is(err, ErrNotFound)  — работает благодаря Unwrap()
```

## Как использовать

```go
// В domain service — оборачивай sentinel в DomainError
return &errors.DomainError{
    Op:  "UserService.Create",
    Err: errors.ErrAlreadyExists,
}

// В infrastructure/HTTP — проверяй через errors.Is
if errors.Is(err, domainerrors.ErrNotFound) {
    httputil.Error(w, http.StatusNotFound, "not found")
}
```

## Решения

**Sentinel vs typed errors**: sentinel errors проще, достаточно для текущего масштаба. При необходимости — можно расширить до typed errors через `errors.As`.

**DomainError.Op**: хранит имя операции (`Service.Method`), чтобы в логах было видно где именно произошла ошибка в цепочке вызовов.

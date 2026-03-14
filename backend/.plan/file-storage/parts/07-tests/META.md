# 07 — Tests

Status: blocked
Size: M
Deps: 01, 02, 03, 04, 05, 06
Agent: auto
Delegatable: yes

## Description
Unit tests (mock interface) + integration tests (gofakes3 in-process S3 mock).

## Tasks
1. Unit tests для application commands — mock FileStorage interface
2. Integration tests для R2 adapter — gofakes3 (in-process, без Docker)
3. HTTP handler tests — httptest + mock storage
4. Config tests — добавить storage в существующие config_test.go

## Files Affected
- internal/storage/application/commands/upload_file_test.go (new)
- internal/storage/application/commands/delete_file_test.go (new)
- internal/storage/infrastructure/providers/r2_test.go (new)
- internal/storage/infrastructure/http/handlers/storage_handler_test.go (new)
- internal/config/config_test.go

## Notes
- gofakes3: `go get github.com/johannesboyne/gofakes3`
- Table-driven tests с subtests (по паттерну проекта)
- `go test -race` обязательно
- Skill hint: go-senior-developer

# 02 — Domain entities & Port interface

Status: ready
Size: M
Deps: —
Agent: auto
Delegatable: yes

## Description
Определить доменные типы (FileInfo, UploadInput/Output) и порт FileStorage. Sentinel errors.

## Tasks
1. Создать `internal/storage/domain/entities/file.go` — FileInfo, UploadInput, UploadOutput structs
2. Создать `internal/storage/domain/entities/errors.go` — ErrNotFound, ErrFileTooLarge, ErrInvalidContentType, ErrStorageUnavailable
3. Создать `internal/storage/application/ports/storage.go` — FileStorage interface (Upload, PresignUpload, PresignDownload, Delete, DeleteMany, Stat, List)
4. Создать doc.go для каждого нового пакета

## Files Affected
- internal/storage/domain/entities/file.go (new)
- internal/storage/domain/entities/errors.go (new)
- internal/storage/application/ports/storage.go (new)
- internal/storage/domain/entities/doc.go (new)
- internal/storage/application/ports/doc.go (new)

## Notes
- FileStorage interface: 1-3 метода на интерфейс — разбей если >3 (Upload/Presign/Delete)
- Или единый интерфейс — зависит от use cases (один consumer → один интерфейс)
- Skill hint: go-google-style-guide, api-design

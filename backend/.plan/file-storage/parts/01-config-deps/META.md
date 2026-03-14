# 01 — Config & Dependencies

Status: ready
Size: S
Deps: —
Agent: none
Delegatable: no

## Description
Добавить StorageConfig в config.go, env overrides, дефолты. Установить aws-sdk-go-v2.

## Tasks
1. `go get` aws-sdk-go-v2 пакеты (aws, config, credentials, service/s3)
2. Добавить `StorageConfig` struct в config.go (endpoint, access_key, secret_key, bucket, region, max_file_size, presign_ttl)
3. Добавить `Storage StorageConfig` в Config struct
4. Добавить defaults для storage
5. Добавить `applyStorageEnv()` в applyEnvOverrides
6. Добавить секцию storage в config.yaml

## Files Affected
- internal/config/config.go
- config.yaml
- .env.example
- go.mod, go.sum

## Notes
- Секреты (access_key, secret_key) в yaml для dev, env vars для production
- Region для R2 = "auto"
- Skill hint: go-senior-developer

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	cfg, err := Load(nonExistentPath(t))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.App.Port != 8080 {
		t.Errorf("App.Port = %d, want 8080", cfg.App.Port)
	}
	if cfg.App.Env != "development" {
		t.Errorf("App.Env = %q, want %q", cfg.App.Env, "development")
	}
	if cfg.Postgres.Port != 5432 {
		t.Errorf("Postgres.Port = %d, want 5432", cfg.Postgres.Port)
	}
	if cfg.Redis.Port != 6379 {
		t.Errorf("Redis.Port = %d, want 6379", cfg.Redis.Port)
	}
	if cfg.AI.DefaultModel != "openai/gpt-4o" {
		t.Errorf("AI.DefaultModel = %q, want %q", cfg.AI.DefaultModel, "openai/gpt-4o")
	}
	if cfg.AI.DefaultProvider != "stub" {
		t.Errorf("AI.DefaultProvider = %q, want %q", cfg.AI.DefaultProvider, "stub")
	}
	if len(cfg.AI.Providers) < 1 {
		t.Errorf("AI.Providers length = %d, want >= 1", len(cfg.AI.Providers))
	}
}

func TestLoad_FromYAML(t *testing.T) {
	yaml := `
app:
  name: test-svc
  env: production
  log_level: warn
  port: 9090
postgres:
  host: db.example.com
  port: 5433
  user: admin
  password: secret
  db: testdb
  ssl_mode: disable
  max_conns: 20
redis:
  host: cache.example.com
  port: 6380
  password: ""
  db: 1
nats:
  url: nats://mq:4222
otel:
  endpoint: otel:4317
  service_name: test-svc
ai:
  default_provider: stub
  default_model: anthropic/claude-3.5-sonnet
  max_tokens: 2048
  temperature: 0.5
  providers:
    - name: stub
    - name: openrouter
      base_url: https://openrouter.ai/api/v1
      extra:
        app_title: test
`
	path := writeTemp(t, yaml)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.App.Name != "test-svc" {
		t.Errorf("App.Name = %q, want %q", cfg.App.Name, "test-svc")
	}
	if cfg.App.Port != 9090 {
		t.Errorf("App.Port = %d, want 9090", cfg.App.Port)
	}
	if cfg.Postgres.Host != "db.example.com" {
		t.Errorf("Postgres.Host = %q, want %q", cfg.Postgres.Host, "db.example.com")
	}
	if cfg.AI.DefaultModel != "anthropic/claude-3.5-sonnet" {
		t.Errorf("AI.DefaultModel = %q, want %q", cfg.AI.DefaultModel, "anthropic/claude-3.5-sonnet")
	}
	if cfg.AI.MaxTokens != 2048 {
		t.Errorf("AI.MaxTokens = %d, want 2048", cfg.AI.MaxTokens)
	}
}

func TestLoad_EnvOverridesYAML(t *testing.T) {
	yaml := `
app:
  name: from-yaml
  env: development
  log_level: info
  port: 8080
postgres:
  host: localhost
  port: 5432
  user: postgres
  password: postgres
  db: lubax
  ssl_mode: disable
  max_conns: 10
redis:
  host: localhost
  port: 6379
  db: 0
nats:
  url: nats://localhost:4222
otel:
  service_name: lubax
ai:
  default_provider: stub
  default_model: openai/gpt-4o
  max_tokens: 4096
  temperature: 0.7
  providers:
    - name: stub
    - name: openrouter
      base_url: https://openrouter.ai/api/v1
      extra:
        app_title: lubax
`
	path := writeTemp(t, yaml)

	t.Setenv("APP_NAME", "from-env")
	t.Setenv("APP_PORT", "9999")
	t.Setenv("AI_API_KEY", "sk-test-key")
	t.Setenv("AI_DEFAULT_MODEL", "anthropic/claude-3-opus")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.App.Name != "from-env" {
		t.Errorf("App.Name = %q, want %q (env override)", cfg.App.Name, "from-env")
	}
	if cfg.App.Port != 9999 {
		t.Errorf("App.Port = %d, want 9999 (env override)", cfg.App.Port)
	}
	if cfg.AI.DefaultModel != "anthropic/claude-3-opus" {
		t.Errorf("AI.DefaultModel = %q, want %q (env override)", cfg.AI.DefaultModel, "anthropic/claude-3-opus")
	}

	// AI_API_KEY должен обновить default provider (stub) в списке
	var stubCfg *AIProviderConfig
	for i := range cfg.AI.Providers {
		if cfg.AI.Providers[i].Name == "stub" {
			stubCfg = &cfg.AI.Providers[i]
			break
		}
	}
	if stubCfg == nil {
		t.Fatal("stub provider not found in Providers")
	}
	if stubCfg.APIKey != "sk-test-key" {
		t.Errorf("stub provider APIKey = %q, want %q (env override)", stubCfg.APIKey, "sk-test-key")
	}
}

func TestLoad_InvalidLogLevel(t *testing.T) {
	t.Setenv("LOG_LEVEL", "invalid")

	_, err := Load(nonExistentPath(t))
	if err == nil {
		t.Fatal("expected error for invalid log level, got nil")
	}
}

func TestPostgresConfig_DSN(t *testing.T) {
	cfg := PostgresConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "secret",
		DB:       "testdb",
		SSLMode:  "disable",
	}

	got := cfg.DSN()
	want := "postgres://postgres:secret@localhost:5432/testdb?sslmode=disable" //nolint:gosec // test data
	if got != want {
		t.Errorf("DSN() = %q, want %q", got, want)
	}
}

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func nonExistentPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "does-not-exist.yaml")
}

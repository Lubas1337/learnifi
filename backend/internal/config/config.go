package config

import (
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"github.com/go-playground/validator/v10"
	"gopkg.in/yaml.v3"
)

// ErrConfigNotFound возвращается если файл конфигурации не найден.
var ErrConfigNotFound = errors.New("config file not found")

// Config содержит всю конфигурацию приложения.
type Config struct {
	App          AppConfig          `yaml:"app"`
	Postgres     PostgresConfig     `yaml:"postgres"`
	Redis        RedisConfig        `yaml:"redis"`
	NATS         NATSConfig         `yaml:"nats"`
	OTEL         OTELConfig         `yaml:"otel"`
	AI           AIConfig           `yaml:"ai"`
	Auth         AuthConfig         `yaml:"auth"`
	Notification NotificationConfig `yaml:"notification"`
	Storage      StorageConfig      `yaml:"storage"`
}

// StorageConfig содержит конфигурацию объектного хранилища (S3/R2).
type StorageConfig struct {
	Endpoint    string `yaml:"endpoint"`
	AccessKey   string `yaml:"access_key"`
	SecretKey   string `yaml:"secret_key"`
	Bucket      string `validate:"required" yaml:"bucket"`
	Region      string `yaml:"region"`
	MaxFileSize int64  `validate:"min=1"    yaml:"max_file_size"`
	PresignTTL  int    `validate:"min=60"   yaml:"presign_ttl"`
}

// AuthConfig содержит конфигурацию авторизации.
type AuthConfig struct {
	JWTSecret         string      `validate:"required,min=16" yaml:"jwt_secret"`
	AccessTokenTTL    int         `validate:"min=60,max=3600"      yaml:"access_token_ttl"`
	RefreshTokenTTL   int         `validate:"min=3600,max=2592000" yaml:"refresh_token_ttl"`
	Argon2Memory      uint32      `validate:"min=16384"            yaml:"argon2_memory"`
	Argon2Iterations  uint32      `validate:"min=1"                yaml:"argon2_iterations"`
	Argon2Parallelism uint8       `validate:"min=1"                yaml:"argon2_parallelism"`
	Google            OAuthConfig `yaml:"google"`
	Apple             OAuthConfig `yaml:"apple"`
}

// OAuthConfig содержит конфигурацию OAuth провайдера.
type OAuthConfig struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	RedirectURL  string `yaml:"redirect_url"`
}

type AppConfig struct {
	Name     string `validate:"required"                             yaml:"name"`
	Env      string `validate:"oneof=development staging production" yaml:"env"`
	LogLevel string `validate:"oneof=debug info warn error"          yaml:"log_level"`
	Port     int    `validate:"min=1,max=65535"                      yaml:"port"`
}

type PostgresConfig struct {
	Host     string `yaml:"host"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DB       string `yaml:"db"`
	SSLMode  string `validate:"oneof=disable require verify-ca verify-full" yaml:"ssl_mode"`
	Port     int    `validate:"min=1,max=65535"                             yaml:"port"`
	MaxConns int32  `validate:"min=1,max=100"                               yaml:"max_conns"`
}

func (c PostgresConfig) DSN() string {
	hostPort := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	return fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=%s",
		c.User, c.Password, hostPort, c.DB, c.SSLMode,
	)
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Password string `yaml:"password"`
	Port     int    `validate:"min=1,max=65535" yaml:"port"`
	DB       int    `validate:"min=0,max=15"    yaml:"db"`
}

type NATSConfig struct {
	URL string `yaml:"url"`
}

type OTELConfig struct {
	Endpoint    string `yaml:"endpoint"`
	ServiceName string `yaml:"service_name"`
}

// AIConfig содержит конфигурацию AI модуля.
type AIConfig struct {
	DefaultProvider string             `validate:"required"         yaml:"default_provider"`
	DefaultModel    string             `yaml:"default_model"`
	MaxTokens       int                `validate:"min=1,max=128000" yaml:"max_tokens"`
	Temperature     float64            `validate:"min=0,max=2"      yaml:"temperature"`
	Providers       []AIProviderConfig `validate:"min=1,dive"       yaml:"providers"`
}

// AIProviderConfig содержит конфигурацию отдельного AI провайдера.
type AIProviderConfig struct {
	Name    string            `validate:"required"    yaml:"name"`
	APIKey  string            `yaml:"api_key"`
	BaseURL string            `yaml:"base_url"`
	Extra   map[string]string `yaml:"extra,omitempty"`
}

// APNsConfig содержит конфигурацию Apple Push Notification service.
type APNsConfig struct {
	KeyPath    string `yaml:"key_path"`
	KeyID      string `yaml:"key_id"`
	TeamID     string `yaml:"team_id"`
	BundleID   string `yaml:"bundle_id"`
	Production bool   `yaml:"production"`
}

// NotificationConfig содержит конфигурацию модуля нотификаций.
type NotificationConfig struct {
	FromEmail       string                       `validate:"required,email" yaml:"from_email"`
	FromName        string                       `validate:"required"       yaml:"from_name"`
	DefaultProvider string                       `validate:"required"       yaml:"default_provider"`
	WebhookSecret   string                       `yaml:"webhook_secret"`
	APNs            APNsConfig                   `yaml:"apns"`
	Providers       []NotificationProviderConfig `validate:"min=1,dive"     yaml:"providers"`
}

// NotificationProviderConfig содержит конфигурацию отдельного провайдера нотификаций.
type NotificationProviderConfig struct {
	Name   string            `validate:"required" yaml:"name"`
	APIKey string            `yaml:"api_key"`
	Extra  map[string]string `yaml:"extra,omitempty"`
}

// Load загружает конфигурацию из YAML файла, затем переопределяет env vars.
func Load(paths ...string) (*Config, error) {
	cfg := defaults()

	yamlPath := "config.yaml"
	if len(paths) > 0 && paths[0] != "" {
		yamlPath = paths[0]
	}

	if err := loadYAML(yamlPath, cfg); err != nil && !errors.Is(err, ErrConfigNotFound) {
		return nil, fmt.Errorf("load yaml: %w", err)
	}

	applyEnvOverrides(cfg)

	validate := validator.New()
	if err := validate.Struct(cfg); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
}

func defaults() *Config {
	return &Config{
		App: AppConfig{
			Name:     "lubax",
			Env:      "development",
			LogLevel: "info",
			Port:     8080,
		},
		Postgres: PostgresConfig{
			Host:     "localhost",
			Port:     5432,
			User:     "postgres",
			Password: "postgres",
			DB:       "lubax",
			SSLMode:  "disable",
			MaxConns: 10,
		},
		Redis: RedisConfig{
			Host: "localhost",
			Port: 6379,
			DB:   0,
		},
		NATS: NATSConfig{
			URL: "nats://localhost:4222",
		},
		OTEL: OTELConfig{
			ServiceName: "lubax",
		},
		Auth: AuthConfig{
			JWTSecret:         "change-me-in-production-min-16ch",
			AccessTokenTTL:    900,     // 15 min
			RefreshTokenTTL:   1209600, // 14 days
			Argon2Memory:      65536,   // 64 MB
			Argon2Iterations:  3,
			Argon2Parallelism: 4,
		},
		AI: AIConfig{
			DefaultProvider: "stub",
			DefaultModel:    "openai/gpt-4o",
			MaxTokens:       4096,
			Temperature:     0.7,
			Providers: []AIProviderConfig{
				{Name: "stub"},
				{Name: "openrouter", BaseURL: "https://openrouter.ai/api/v1",
					Extra: map[string]string{"app_title": "lubax"}},
			},
		},
		Notification: NotificationConfig{
			FromEmail:       "noreply@example.com",
			FromName:        "Lubax",
			DefaultProvider: "log",
			Providers: []NotificationProviderConfig{
				{Name: "log"},
			},
		},
		Storage: StorageConfig{
			Region:      "auto",
			Bucket:      "lubax",
			MaxFileSize: 10 * 1024 * 1024, // 10 MB
			PresignTTL:  900,              // 15 min
		},
	}
}

func loadYAML(path string, cfg *Config) error {
	clean := filepath.Clean(path)
	data, err := os.ReadFile(clean)
	if err != nil {
		if os.IsNotExist(err) {
			return ErrConfigNotFound
		}
		return fmt.Errorf("read %s: %w", clean, err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("parse %s: %w", clean, err)
	}

	return nil
}

// applyEnvOverrides переопределяет значения из env vars (для секретов и деплоя).
func applyEnvOverrides(cfg *Config) {
	applyAppEnv(cfg)
	applyPostgresEnv(cfg)
	applyRedisEnv(cfg)
	applyInfraEnv(cfg)
	applyAuthEnv(cfg)
	applyAIEnv(cfg)
	applyNotificationEnv(cfg)
	applyStorageEnv(cfg)
}

func applyAppEnv(cfg *Config) {
	overrideStr("APP_NAME", &cfg.App.Name)
	overrideStr("APP_ENV", &cfg.App.Env)
	overrideStr("LOG_LEVEL", &cfg.App.LogLevel)
	overrideInt("APP_PORT", &cfg.App.Port)
}

func applyPostgresEnv(cfg *Config) {
	overrideStr("POSTGRES_HOST", &cfg.Postgres.Host)
	overrideInt("POSTGRES_PORT", &cfg.Postgres.Port)
	overrideStr("POSTGRES_USER", &cfg.Postgres.User)
	overrideStr("POSTGRES_PASSWORD", &cfg.Postgres.Password)
	overrideStr("POSTGRES_DB", &cfg.Postgres.DB)
	overrideStr("POSTGRES_SSL_MODE", &cfg.Postgres.SSLMode)
	overrideInt32("POSTGRES_MAX_CONNS", &cfg.Postgres.MaxConns)
}

func applyRedisEnv(cfg *Config) {
	overrideStr("REDIS_HOST", &cfg.Redis.Host)
	overrideInt("REDIS_PORT", &cfg.Redis.Port)
	overrideStr("REDIS_PASSWORD", &cfg.Redis.Password)
	overrideInt("REDIS_DB", &cfg.Redis.DB)
}

func applyInfraEnv(cfg *Config) {
	overrideStr("NATS_URL", &cfg.NATS.URL)
	overrideStr("OTEL_ENDPOINT", &cfg.OTEL.Endpoint)
	overrideStr("OTEL_SERVICE_NAME", &cfg.OTEL.ServiceName)
}

func applyAuthEnv(cfg *Config) {
	overrideStr("AUTH_JWT_SECRET", &cfg.Auth.JWTSecret)
	overrideInt("AUTH_ACCESS_TOKEN_TTL", &cfg.Auth.AccessTokenTTL)
	overrideInt("AUTH_REFRESH_TOKEN_TTL", &cfg.Auth.RefreshTokenTTL)
	overrideStr("GOOGLE_CLIENT_ID", &cfg.Auth.Google.ClientID)
	overrideStr("GOOGLE_CLIENT_SECRET", &cfg.Auth.Google.ClientSecret)
	overrideStr("GOOGLE_REDIRECT_URL", &cfg.Auth.Google.RedirectURL)
	overrideStr("APPLE_CLIENT_ID", &cfg.Auth.Apple.ClientID)
	overrideStr("APPLE_CLIENT_SECRET", &cfg.Auth.Apple.ClientSecret)
	overrideStr("APPLE_REDIRECT_URL", &cfg.Auth.Apple.RedirectURL)
}

func applyAIEnv(cfg *Config) {
	overrideStr("AI_PROVIDER", &cfg.AI.DefaultProvider)
	overrideStr("AI_DEFAULT_MODEL", &cfg.AI.DefaultModel)
	overrideInt("AI_MAX_TOKENS", &cfg.AI.MaxTokens)
	overrideFloat("AI_TEMPERATURE", &cfg.AI.Temperature)
	applyProviderEnv(cfg)
}

func applyProviderEnv(cfg *Config) {
	apiKey := os.Getenv("AI_API_KEY")
	baseURL := os.Getenv("AI_BASE_URL")
	appTitle := os.Getenv("AI_APP_TITLE")

	if apiKey == "" && baseURL == "" && appTitle == "" {
		return
	}

	idx := findProviderIndex(cfg.AI.Providers, cfg.AI.DefaultProvider)
	if idx == -1 {
		cfg.AI.Providers = append(cfg.AI.Providers, AIProviderConfig{
			Name: cfg.AI.DefaultProvider, APIKey: apiKey, BaseURL: baseURL,
		})
		return
	}

	overrideStr("AI_API_KEY", &cfg.AI.Providers[idx].APIKey)
	overrideStr("AI_BASE_URL", &cfg.AI.Providers[idx].BaseURL)

	if appTitle != "" {
		if cfg.AI.Providers[idx].Extra == nil {
			cfg.AI.Providers[idx].Extra = make(map[string]string)
		}
		cfg.AI.Providers[idx].Extra["app_title"] = appTitle
	}
}

func applyNotificationEnv(cfg *Config) {
	overrideStr("NOTIFICATION_FROM_EMAIL", &cfg.Notification.FromEmail)
	overrideStr("NOTIFICATION_FROM_NAME", &cfg.Notification.FromName)
	overrideStr("NOTIFICATION_PROVIDER", &cfg.Notification.DefaultProvider)
	overrideStr("NOTIFICATION_WEBHOOK_SECRET", &cfg.Notification.WebhookSecret)

	if apiKey := os.Getenv("RESEND_API_KEY"); apiKey != "" {
		idx := findNotificationProviderIndex(cfg.Notification.Providers, "resend")
		if idx == -1 {
			cfg.Notification.Providers = append(cfg.Notification.Providers, NotificationProviderConfig{
				Name:   "resend",
				APIKey: apiKey,
			})
		} else {
			cfg.Notification.Providers[idx].APIKey = apiKey
		}
	}

	applyAPNsEnv(cfg)
}

func applyAPNsEnv(cfg *Config) {
	overrideStr("APNS_KEY_PATH", &cfg.Notification.APNs.KeyPath)
	overrideStr("APNS_KEY_ID", &cfg.Notification.APNs.KeyID)
	overrideStr("APNS_TEAM_ID", &cfg.Notification.APNs.TeamID)
	overrideStr("APNS_BUNDLE_ID", &cfg.Notification.APNs.BundleID)
	overrideBool("APNS_PRODUCTION", &cfg.Notification.APNs.Production)
}

func applyStorageEnv(cfg *Config) {
	overrideStr("R2_ENDPOINT", &cfg.Storage.Endpoint)
	overrideStr("R2_ACCESS_KEY", &cfg.Storage.AccessKey)
	overrideStr("R2_SECRET_KEY", &cfg.Storage.SecretKey)
	overrideStr("R2_BUCKET", &cfg.Storage.Bucket)
	overrideStr("R2_REGION", &cfg.Storage.Region)
	overrideInt64("R2_MAX_FILE_SIZE", &cfg.Storage.MaxFileSize)
	overrideInt("R2_PRESIGN_TTL", &cfg.Storage.PresignTTL)
}

func findNotificationProviderIndex(providers []NotificationProviderConfig, name string) int {
	for i := range providers {
		if providers[i].Name == name {
			return i
		}
	}
	return -1
}

func findProviderIndex(providers []AIProviderConfig, name string) int {
	for i := range providers {
		if providers[i].Name == name {
			return i
		}
	}
	return -1
}

func overrideStr(env string, dst *string) {
	if v := os.Getenv(env); v != "" {
		*dst = v
	}
}

func overrideInt(env string, dst *int) {
	if v := os.Getenv(env); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			*dst = p
		}
	}
}

func overrideInt32(env string, dst *int32) {
	if v := os.Getenv(env); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p >= 0 && p <= math.MaxInt32 {
			*dst = int32(p) //nolint:gosec // bounds checked above
		}
	}
}

func overrideInt64(env string, dst *int64) {
	if v := os.Getenv(env); v != "" {
		if p, err := strconv.ParseInt(v, 10, 64); err == nil {
			*dst = p
		}
	}
}

func overrideFloat(env string, dst *float64) {
	if v := os.Getenv(env); v != "" {
		if p, err := strconv.ParseFloat(v, 64); err == nil {
			*dst = p
		}
	}
}

func overrideBool(env string, dst *bool) {
	if v := os.Getenv(env); v != "" {
		*dst = v == "true"
	}
}

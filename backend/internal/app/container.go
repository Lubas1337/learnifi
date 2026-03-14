package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/redis/go-redis/v9"

	"lubax.net/internal/ai"
	"lubax.net/internal/application/commands"
	"lubax.net/internal/application/ports"
	"lubax.net/internal/application/queries"
	"lubax.net/internal/config"
	"lubax.net/internal/domain/services"
	"lubax.net/internal/infrastructure/auth"
	"lubax.net/internal/infrastructure/external"
	"lubax.net/internal/infrastructure/http/handlers"
	"lubax.net/internal/infrastructure/messaging"
	"lubax.net/internal/infrastructure/persistence"
	"lubax.net/internal/notification"
	"lubax.net/internal/storage"
)

type Container struct {
	PostgresPool *pgxpool.Pool
	RedisClient  *redis.Client
	NATSConn     *nats.Conn
	JetStream    jetstream.JetStream

	HealthHandler          *handlers.HealthHandler
	AuthHandler            *handlers.AuthHandler
	TokenService           ports.TokenService
	AIContainer            *ai.Container
	NotificationContainer  *notification.Container
	StorageContainer       *storage.Container
}

func NewContainer(ctx context.Context, cfg *config.Config, logger *slog.Logger) (*Container, error) {
	pool, err := persistence.NewPostgresPool(ctx, cfg.Postgres, logger)
	if err != nil {
		return nil, fmt.Errorf("init postgres: %w", err)
	}

	redisClient, err := persistence.NewRedisClient(ctx, cfg.Redis, logger)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("init redis: %w", err)
	}

	nc, js, err := messaging.NewNATSConnection(cfg.NATS, logger)
	if err != nil {
		pool.Close()
		_ = redisClient.Close()
		return nil, fmt.Errorf("init nats: %w", err)
	}

	pgHealth := persistence.NewPostgresHealthChecker(pool)
	redisHealth := persistence.NewRedisHealthChecker(redisClient)
	natsHealth := messaging.NewNATSHealthChecker(nc)

	checkHealthHandler := queries.NewCheckHealthHandler(
		[]ports.HealthChecker{pgHealth, redisHealth, natsHealth}...,
	)
	healthHandler := handlers.NewHealthHandler(checkHealthHandler)

	aiContainer, err := ai.NewContainer(cfg.AI, logger, nil)
	if err != nil {
		nc.Close()
		_ = redisClient.Close()
		pool.Close()
		return nil, fmt.Errorf("init ai: %w", err)
	}

	// Auth wiring
	tokenService, authHandler := initAuth(cfg.Auth, pool, logger)

	// Notification wiring
	notifContainer, err := notification.NewContainer(cfg.Notification, pool, js, logger)
	if err != nil {
		nc.Close()
		_ = redisClient.Close()
		pool.Close()
		return nil, fmt.Errorf("init notification: %w", err)
	}

	// Storage wiring
	storageContainer, err := storage.NewContainer(ctx, cfg.Storage, logger)
	if err != nil {
		nc.Close()
		_ = redisClient.Close()
		pool.Close()
		return nil, fmt.Errorf("init storage: %w", err)
	}

	return &Container{
		PostgresPool:          pool,
		RedisClient:           redisClient,
		NATSConn:              nc,
		JetStream:             js,
		HealthHandler:         healthHandler,
		AuthHandler:           authHandler,
		TokenService:          tokenService,
		AIContainer:           aiContainer,
		NotificationContainer: notifContainer,
		StorageContainer:      storageContainer,
	}, nil
}

func initAuth(cfg config.AuthConfig, pool *pgxpool.Pool, logger *slog.Logger) (ports.TokenService, *handlers.AuthHandler) {
	accessTTL := time.Duration(cfg.AccessTokenTTL) * time.Second
	refreshTTL := time.Duration(cfg.RefreshTokenTTL) * time.Second

	tokenService := auth.NewJWTService(cfg.JWTSecret, accessTTL)
	hasher := auth.NewArgon2Hasher(cfg.Argon2Memory, cfg.Argon2Iterations, cfg.Argon2Parallelism)

	userRepo := persistence.NewUserPostgres(pool)
	sessionRepo := persistence.NewSessionPostgres(pool)
	vtRepo := persistence.NewVerificationTokenPostgres(pool)

	emailSender := external.NewLogEmailSender(logger, "http://localhost:3000")

	authService := services.NewAuthService(userRepo, hasher)

	issueTokens := commands.NewIssueTokensHandler(tokenService, sessionRepo, refreshTTL, logger)
	refreshTokens := commands.NewRefreshTokensHandler(tokenService, sessionRepo, userRepo, refreshTTL, logger)

	registerHandler := commands.NewRegisterUserHandler(authService, issueTokens, logger)
	loginHandler := commands.NewLoginUserHandler(authService, issueTokens, logger)
	logoutHandler := commands.NewLogoutUserHandler(sessionRepo, logger)

	verifyEmailHandler := commands.NewVerifyEmailHandler(vtRepo, userRepo, logger)
	forgotPasswordHandler := commands.NewForgotPasswordHandler(userRepo, vtRepo, emailSender, logger)
	resetPasswordHandler := commands.NewResetPasswordHandler(vtRepo, userRepo, sessionRepo, hasher, logger)

	socialLoginHandler := commands.NewSocialLoginHandler(userRepo, issueTokens, logger)
	getCurrentUserHandler := queries.NewGetCurrentUserHandler(userRepo)

	oauthProviders := make(map[string]ports.OAuthProvider)
	if cfg.Google.ClientID != "" {
		oauthProviders["google"] = auth.NewGoogleOAuth(cfg.Google.ClientID, cfg.Google.ClientSecret, cfg.Google.RedirectURL)
	}
	if cfg.Apple.ClientID != "" {
		oauthProviders["apple"] = auth.NewAppleOAuth(cfg.Apple.ClientID, cfg.Apple.ClientSecret, cfg.Apple.RedirectURL)
	}

	authHandler := handlers.NewAuthHandler(
		registerHandler, loginHandler, refreshTokens, logoutHandler,
		verifyEmailHandler, forgotPasswordHandler, resetPasswordHandler,
		socialLoginHandler, getCurrentUserHandler, oauthProviders,
	)

	return tokenService, authHandler
}

func (c *Container) Close() {
	if c.NATSConn != nil {
		c.NATSConn.Close()
	}
	if c.RedisClient != nil {
		_ = c.RedisClient.Close()
	}
	if c.PostgresPool != nil {
		c.PostgresPool.Close()
	}
}

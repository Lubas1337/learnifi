package httpserver

import (
	"log/slog"

	"github.com/go-chi/chi/v5"

	aihandlers "lubax.net/internal/ai/infrastructure/http/handlers"
	"lubax.net/internal/application/ports"
	"lubax.net/internal/infrastructure/http/handlers"
	"lubax.net/internal/infrastructure/http/middleware"
	notifhandlers "lubax.net/internal/notification/infrastructure/http/handlers"
	storagehandlers "lubax.net/internal/storage/infrastructure/http/handlers"
)

func NewRouter(
	healthHandler *handlers.HealthHandler,
	authHandler *handlers.AuthHandler,
	aiChatHandler *aihandlers.ChatHandler,
	notifHandler *notifhandlers.NotificationHandler,
	webhookHandler *notifhandlers.WebhookHandler,
	deviceHandler *notifhandlers.DeviceHandler,
	storageHandler *storagehandlers.StorageHandler,
	tokenService ports.TokenService,
	logger *slog.Logger,
) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.Recovery(logger))
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger(logger))
	r.Use(middleware.CORS())
	r.Use(middleware.RateLimit(100, 200))

	r.Route("/health", func(r chi.Router) {
		r.Get("/live", healthHandler.LivenessCheck)
		r.Get("/ready", healthHandler.ReadinessCheck)
	})

	authRL := middleware.DefaultAuthRateLimitConfig()
	r.Route("/auth", func(r chi.Router) {
		r.With(middleware.AuthRateLimit(authRL.RegisterRPS, authRL.RegisterBurst)).
			Post("/register", authHandler.Register)
		r.With(middleware.AuthRateLimit(authRL.LoginRPS, authRL.LoginBurst)).
			Post("/login", authHandler.Login)
		r.With(middleware.AuthRateLimit(authRL.RefreshRPS, authRL.RefreshBurst)).
			Post("/refresh", authHandler.Refresh)
		r.Post("/verify-email", authHandler.VerifyEmail)
		r.Post("/forgot-password", authHandler.ForgotPassword)
		r.Post("/reset-password", authHandler.ResetPassword)
		r.Get("/{provider}", authHandler.OAuthRedirect)
		r.Get("/{provider}/callback", authHandler.OAuthCallback)

		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(tokenService))
			r.Get("/me", authHandler.Me)
			r.Post("/logout", authHandler.Logout)
		})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.Auth(tokenService))
		r.Post("/chat/completions", aiChatHandler.CreateCompletion)

		r.Route("/devices", func(r chi.Router) {
			r.Post("/", deviceHandler.RegisterDevice)
			r.Get("/", deviceHandler.ListDevices)
			r.Delete("/{token}", deviceHandler.DeleteDevice)
		})

		r.Route("/notifications", func(r chi.Router) {
			r.Post("/", notifHandler.SendNotification)
			r.Get("/", notifHandler.ListNotifications)
			r.Get("/unread/count", notifHandler.CountUnread)
			r.Patch("/{id}/read", notifHandler.MarkRead)
			r.Get("/preferences", notifHandler.GetPreferences)
			r.Put("/preferences", notifHandler.UpdatePreferences)
		})

		r.Route("/storage", func(r chi.Router) {
			r.Post("/upload", storageHandler.Upload)
			r.Post("/presign/upload", storageHandler.PresignUpload)
			r.Post("/presign/download", storageHandler.PresignDownload)
			r.Delete("/", storageHandler.Delete)
		})
	})

	// Webhooks (no auth — external callbacks)
	r.Route("/webhooks", func(r chi.Router) {
		r.Post("/resend", webhookHandler.HandleResendWebhook)
	})

	return r
}

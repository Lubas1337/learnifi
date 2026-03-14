package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/domain/repositories"
)

// WebhookHandler обрабатывает delivery webhooks от Resend.
type WebhookHandler struct {
	notifRepo     repositories.NotificationRepository
	webhookSecret string
	logger        *slog.Logger
}

// NewWebhookHandler создаёт WebhookHandler.
func NewWebhookHandler(
	notifRepo repositories.NotificationRepository,
	webhookSecret string,
	logger *slog.Logger,
) *WebhookHandler {
	return &WebhookHandler{
		notifRepo:     notifRepo,
		webhookSecret: webhookSecret,
		logger:        logger,
	}
}

type resendWebhookPayload struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type resendEmailData struct {
	EmailID   string   `json:"email_id"`
	To        []string `json:"to"`
	From      string   `json:"from"`
	Subject   string   `json:"subject"`
	CreatedAt string   `json:"created_at"`
}

type resendBounceData struct {
	EmailID string `json:"email_id"`
	Message string `json:"message"`
}

// HandleResendWebhook обрабатывает POST /webhooks/resend.
func (h *WebhookHandler) HandleResendWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("webhook: read body failed", "error", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if h.webhookSecret != "" {
		svixID := r.Header.Get("svix-id")
		svixTimestamp := r.Header.Get("svix-timestamp")
		svixSignature := r.Header.Get("svix-signature")

		if svixID == "" || svixTimestamp == "" || svixSignature == "" {
			h.logger.Warn("webhook: missing svix headers")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		h.logger.Debug("webhook: svix headers present",
			"svix_id", svixID,
			"svix_timestamp", svixTimestamp,
		)
	}

	var payload resendWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		h.logger.Error("webhook: parse payload failed", "error", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	h.logger.Info("webhook: received", "type", payload.Type)

	if err := h.processEvent(r.Context(), payload); err != nil {
		h.logger.Error("webhook: process event failed",
			"type", payload.Type,
			"error", err,
		)
	}

	w.WriteHeader(http.StatusOK)
}

func (h *WebhookHandler) processEvent(ctx context.Context, payload resendWebhookPayload) error {
	switch payload.Type {
	case "email.sent":
		return h.handleEmailSent(ctx, payload.Data)
	case "email.delivered":
		return h.handleEmailDelivered(ctx, payload.Data)
	case "email.bounced":
		return h.handleEmailBounced(ctx, payload.Data)
	case "email.complained":
		return h.handleEmailFailed(ctx, payload.Data, "complained")
	case "email.delivery_delayed":
		h.logger.Warn("webhook: delivery delayed", "data", string(payload.Data))
		return nil
	case "email.opened", "email.clicked":
		h.logger.Info("webhook: tracking event", "type", payload.Type)
		return nil
	default:
		h.logger.Warn("webhook: unknown event type", "type", payload.Type)
		return nil
	}
}

func (h *WebhookHandler) handleEmailSent(ctx context.Context, data json.RawMessage) error {
	var d resendEmailData
	if err := json.Unmarshal(data, &d); err != nil {
		return fmt.Errorf("parse sent data: %w", err)
	}
	return h.updateStatus(ctx, d.EmailID, func(n *entities.Notification) *entities.Notification {
		updated := n.MarkSent(d.EmailID)
		return &updated
	})
}

func (h *WebhookHandler) handleEmailDelivered(ctx context.Context, data json.RawMessage) error {
	var d resendEmailData
	if err := json.Unmarshal(data, &d); err != nil {
		return fmt.Errorf("parse delivered data: %w", err)
	}
	return h.updateStatus(ctx, d.EmailID, func(n *entities.Notification) *entities.Notification {
		updated := n.MarkDelivered()
		return &updated
	})
}

func (h *WebhookHandler) handleEmailBounced(ctx context.Context, data json.RawMessage) error {
	var d resendBounceData
	if err := json.Unmarshal(data, &d); err != nil {
		return fmt.Errorf("parse bounce data: %w", err)
	}
	reason := "bounced"
	if d.Message != "" {
		reason = d.Message
	}
	return h.updateStatus(ctx, d.EmailID, func(n *entities.Notification) *entities.Notification {
		updated := n.MarkFailed(reason)
		return &updated
	})
}

func (h *WebhookHandler) handleEmailFailed(ctx context.Context, data json.RawMessage, reason string) error {
	var d resendEmailData
	if err := json.Unmarshal(data, &d); err != nil {
		return fmt.Errorf("parse failed data: %w", err)
	}
	return h.updateStatus(ctx, d.EmailID, func(n *entities.Notification) *entities.Notification {
		updated := n.MarkFailed(reason)
		return &updated
	})
}

func (h *WebhookHandler) updateStatus(
	ctx context.Context,
	emailID string,
	transform func(*entities.Notification) *entities.Notification,
) error {
	notification, err := h.notifRepo.FindByProviderRef(ctx, emailID)
	if err != nil {
		return fmt.Errorf("find notification by ref %s: %w", emailID, err)
	}
	if notification == nil {
		h.logger.Warn("webhook: notification not found", "provider_ref", emailID)
		return nil
	}

	if notification.IsTerminal() {
		h.logger.Debug("webhook: notification already terminal",
			"id", notification.ID,
			"status", notification.Status,
		)
		return nil
	}

	updated := transform(notification)
	if err := h.notifRepo.Update(ctx, updated); err != nil {
		return fmt.Errorf("update notification %s: %w", notification.ID, err)
	}

	h.logger.Info("webhook: notification status updated",
		"id", notification.ID,
		"status", updated.Status,
		"provider_ref", emailID,
	)
	return nil
}

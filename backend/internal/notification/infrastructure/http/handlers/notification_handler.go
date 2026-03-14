package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
	"lubax.net/internal/infrastructure/http/middleware"
	"lubax.net/internal/notification/application/commands"
	"lubax.net/internal/notification/application/queries"
)

// NotificationHandler обрабатывает HTTP запросы для нотификаций.
type NotificationHandler struct {
	sendNotification  *commands.SendNotificationHandler
	markRead          *commands.MarkReadHandler
	updatePreferences *commands.UpdatePreferencesHandler
	listNotifications *queries.ListNotificationsHandler
	getPreferences    *queries.GetPreferencesHandler
	countUnread       *queries.CountUnreadHandler
	logger            *slog.Logger
}

// NewNotificationHandler создаёт NotificationHandler.
func NewNotificationHandler(
	sendNotification *commands.SendNotificationHandler,
	markRead *commands.MarkReadHandler,
	updatePreferences *commands.UpdatePreferencesHandler,
	listNotifications *queries.ListNotificationsHandler,
	getPreferences *queries.GetPreferencesHandler,
	countUnread *queries.CountUnreadHandler,
	logger *slog.Logger,
) *NotificationHandler {
	return &NotificationHandler{
		sendNotification:  sendNotification,
		markRead:          markRead,
		updatePreferences: updatePreferences,
		listNotifications: listNotifications,
		getPreferences:    getPreferences,
		countUnread:       countUnread,
		logger:            logger,
	}
}

type sendNotificationRequest struct {
	Channel      string            `json:"channel"`
	Type         string            `json:"type"`
	TemplateName string            `json:"template_name,omitempty"`
	Subject      string            `json:"subject"`
	Body         string            `json:"body"`
	Vars         map[string]string `json:"vars,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

type sendNotificationResponse struct {
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status"`
}

type notificationDTO struct {
	ID        uuid.UUID `json:"id"`
	Channel   string    `json:"channel"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	CreatedAt string    `json:"created_at"`
	ReadAt    *string   `json:"read_at,omitempty"`
}

type paginationMeta struct {
	Total  int64 `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

type listNotificationsResponse struct {
	Data []notificationDTO `json:"data"`
	Meta paginationMeta    `json:"meta"`
}

type countUnreadResponse struct {
	Count int64 `json:"count"`
}

type updatePreferenceRequest struct {
	Type    string `json:"type"`
	Channel string `json:"channel"`
	Enabled bool   `json:"enabled"`
}

type preferenceDTO struct {
	ID      uuid.UUID `json:"id"`
	Type    string    `json:"type"`
	Channel string    `json:"channel"`
	Enabled bool      `json:"enabled"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// SendNotification обрабатывает POST /notifications.
func (h *NotificationHandler) SendNotification(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	var req sendNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	if req.Channel == "" || req.Type == "" || req.Subject == "" || req.Body == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "channel, type, subject, and body are required"})
		return
	}

	result, err := h.sendNotification.Handle(r.Context(), commands.SendNotificationCommand{
		UserID:       userID,
		Channel:      entities.Channel(req.Channel),
		Type:         entities.NotificationType(req.Type),
		TemplateName: req.TemplateName,
		Subject:      req.Subject,
		Body:         req.Body,
		Vars:         req.Vars,
		Metadata:     req.Metadata,
	})
	if err != nil {
		writeNotificationError(w, err, h.logger)
		return
	}

	writeJSON(w, http.StatusCreated, sendNotificationResponse{
		ID:     result.NotificationID,
		Status: string(result.Status),
	})
}

// ListNotifications обрабатывает GET /notifications.
func (h *NotificationHandler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	limit := parseIntParam(r, "limit", 20)
	offset := parseIntParam(r, "offset", 0)

	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	result, err := h.listNotifications.Handle(r.Context(), queries.ListNotificationsQuery{
		UserID: userID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		writeNotificationError(w, err, h.logger)
		return
	}

	dtos := make([]notificationDTO, 0, len(result.Notifications))
	for _, n := range result.Notifications {
		dtos = append(dtos, toNotificationDTO(n))
	}

	writeJSON(w, http.StatusOK, listNotificationsResponse{
		Data: dtos,
		Meta: paginationMeta{
			Total:  result.Total,
			Limit:  limit,
			Offset: offset,
		},
	})
}

// CountUnread обрабатывает GET /notifications/unread/count.
func (h *NotificationHandler) CountUnread(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	count, err := h.countUnread.Handle(r.Context(), queries.CountUnreadQuery{
		UserID: userID,
	})
	if err != nil {
		writeNotificationError(w, err, h.logger)
		return
	}

	writeJSON(w, http.StatusOK, countUnreadResponse{Count: count})
}

// MarkRead обрабатывает PATCH /notifications/{id}/read.
func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	idStr := chi.URLParam(r, "id")
	notificationID, err := uuid.Parse(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid notification id"})
		return
	}

	if err := h.markRead.Handle(r.Context(), commands.MarkReadCommand{
		NotificationID: notificationID,
		UserID:         userID,
	}); err != nil {
		writeNotificationError(w, err, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetPreferences обрабатывает GET /notifications/preferences.
func (h *NotificationHandler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	prefs, err := h.getPreferences.Handle(r.Context(), queries.GetPreferencesQuery{
		UserID: userID,
	})
	if err != nil {
		writeNotificationError(w, err, h.logger)
		return
	}

	dtos := make([]preferenceDTO, 0, len(prefs))
	for _, p := range prefs {
		dtos = append(dtos, preferenceDTO{
			ID:      p.ID,
			Type:    string(p.Type),
			Channel: string(p.Channel),
			Enabled: p.Enabled,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": dtos})
}

// UpdatePreferences обрабатывает PUT /notifications/preferences.
func (h *NotificationHandler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	var req updatePreferenceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	if req.Type == "" || req.Channel == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "type and channel are required"})
		return
	}

	if err := h.updatePreferences.Handle(r.Context(), commands.UpdatePreferencesCommand{
		UserID:  userID,
		Type:    entities.NotificationType(req.Type),
		Channel: entities.Channel(req.Channel),
		Enabled: req.Enabled,
	}); err != nil {
		writeNotificationError(w, err, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeNotificationError(w http.ResponseWriter, err error, logger *slog.Logger) {
	var domainErr *domainerrors.DomainError
	if errors.As(err, &domainErr) {
		switch {
		case errors.Is(domainErr, domainerrors.ErrNotFound):
			writeJSON(w, http.StatusNotFound, errorResponse{Error: "not found"})
		case errors.Is(domainErr, domainerrors.ErrInvalidInput):
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid input"})
		case errors.Is(domainErr, domainerrors.ErrChannelDisabled):
			writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "channel disabled"})
		case errors.Is(domainErr, domainerrors.ErrForbidden):
			writeJSON(w, http.StatusForbidden, errorResponse{Error: "forbidden"})
		default:
			logger.Error("notification handler error", "error", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		}
		return
	}
	logger.Error("notification handler error", "error", err)
	writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func parseIntParam(r *http.Request, name string, defaultVal int) int {
	s := r.URL.Query().Get(name)
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}

func toNotificationDTO(n *entities.Notification) notificationDTO {
	dto := notificationDTO{
		ID:        n.ID,
		Channel:   string(n.Channel),
		Type:      string(n.Type),
		Status:    string(n.Status),
		Subject:   n.Subject,
		Body:      n.Body,
		CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if n.ReadAt != nil {
		readAt := n.ReadAt.Format("2006-01-02T15:04:05Z07:00")
		dto.ReadAt = &readAt
	}
	return dto
}

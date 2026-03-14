package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/domain/repositories"
	"lubax.net/internal/infrastructure/http/middleware"
)

// DeviceHandler обрабатывает HTTP запросы для регистрации устройств.
type DeviceHandler struct {
	deviceRepo repositories.DeviceTokenRepository
	logger     *slog.Logger
}

// NewDeviceHandler создаёт DeviceHandler.
func NewDeviceHandler(deviceRepo repositories.DeviceTokenRepository, logger *slog.Logger) *DeviceHandler {
	return &DeviceHandler{
		deviceRepo: deviceRepo,
		logger:     logger,
	}
}

type registerDeviceRequest struct {
	Token       string `json:"token"`
	Platform    string `json:"platform"`
	Environment string `json:"environment"`
}

type registerDeviceResponse struct {
	ID    uuid.UUID `json:"id"`
	Token string    `json:"token"`
}

type deviceDTO struct {
	ID          uuid.UUID `json:"id"`
	Token       string    `json:"token"`
	Platform    string    `json:"platform"`
	Environment string    `json:"environment"`
	CreatedAt   string    `json:"created_at"`
}

type listDevicesResponse struct {
	Data []deviceDTO `json:"data"`
}

// RegisterDevice обрабатывает POST /devices.
func (h *DeviceHandler) RegisterDevice(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	var req registerDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	if req.Token == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "token is required"})
		return
	}

	if req.Platform != "ios" && req.Platform != "android" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "platform must be ios or android"})
		return
	}

	env := entities.APNsEnvironment(req.Environment)
	if req.Environment == "" {
		env = entities.APNsProduction
	}

	dt := entities.NewDeviceToken(userID, req.Token, entities.Platform(req.Platform), env)

	if err := h.deviceRepo.Upsert(r.Context(), &dt); err != nil {
		h.logger.Error("upsert device token failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}

	writeJSON(w, http.StatusCreated, registerDeviceResponse{
		ID:    dt.ID,
		Token: dt.Token,
	})
}

// ListDevices обрабатывает GET /devices.
func (h *DeviceHandler) ListDevices(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	tokens, err := h.deviceRepo.FindByUserID(r.Context(), userID)
	if err != nil {
		h.logger.Error("find device tokens failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}

	dtos := make([]deviceDTO, 0, len(tokens))
	for _, t := range tokens {
		dtos = append(dtos, deviceDTO{
			ID:          t.ID,
			Token:       t.Token,
			Platform:    string(t.Platform),
			Environment: string(t.Environment),
			CreatedAt:   t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	writeJSON(w, http.StatusOK, listDevicesResponse{Data: dtos})
}

// DeleteDevice обрабатывает DELETE /devices/{token}.
func (h *DeviceHandler) DeleteDevice(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	if token == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "token is required"})
		return
	}

	if err := h.deviceRepo.DeleteByToken(r.Context(), token); err != nil {
		h.logger.Error("delete device token failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

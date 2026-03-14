package handlers

import (
	"net/http"

	"lubax.net/internal/application/queries"
	"lubax.net/pkg/httputil"
)

type HealthHandler struct {
	checkHealth *queries.CheckHealthHandler
}

func NewHealthHandler(checkHealth *queries.CheckHealthHandler) *HealthHandler {
	return &HealthHandler{checkHealth: checkHealth}
}

func (h *HealthHandler) LivenessCheck(w http.ResponseWriter, _ *http.Request) {
	httputil.JSON(w, http.StatusOK, map[string]string{"status": "alive"})
}

func (h *HealthHandler) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	state := h.checkHealth.Handle(r.Context())

	status := http.StatusOK
	if !state.IsHealthy() {
		status = http.StatusServiceUnavailable
	}

	httputil.JSON(w, status, state)
}

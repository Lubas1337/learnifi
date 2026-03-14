package queries

import (
	"context"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
)

type CheckHealthHandler struct {
	checkers []ports.HealthChecker
}

func NewCheckHealthHandler(checkers ...ports.HealthChecker) *CheckHealthHandler {
	return &CheckHealthHandler{checkers: checkers}
}

func (h *CheckHealthHandler) Handle(ctx context.Context) entities.HealthState {
	components := make([]entities.ComponentStatus, 0, len(h.checkers))

	for _, checker := range h.checkers {
		components = append(components, checker.CheckHealth(ctx))
	}

	state := entities.HealthState{
		Status:     entities.HealthStatusUp,
		Components: components,
	}

	if !state.IsHealthy() {
		state.Status = entities.HealthStatusDown
	}

	return state
}

package queries

import (
	"context"
	"testing"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
)

type mockHealthChecker struct {
	name   string
	status entities.ComponentStatus
}

func (m *mockHealthChecker) Name() string { return m.name }

func (m *mockHealthChecker) CheckHealth(_ context.Context) entities.ComponentStatus {
	return m.status
}

var _ ports.HealthChecker = (*mockHealthChecker)(nil)

func TestCheckHealthHandler_Handle(t *testing.T) {
	tests := []struct {
		name        string
		checkers    []mockHealthChecker
		wantHealthy bool
		wantStatus  entities.HealthStatus
	}{
		{
			name:        "no checkers",
			checkers:    nil,
			wantHealthy: true,
			wantStatus:  entities.HealthStatusUp,
		},
		{
			name: "all up",
			checkers: []mockHealthChecker{
				{name: "postgres", status: entities.ComponentStatus{Name: "postgres", Status: entities.HealthStatusUp}},
				{name: "redis", status: entities.ComponentStatus{Name: "redis", Status: entities.HealthStatusUp}},
			},
			wantHealthy: true,
			wantStatus:  entities.HealthStatusUp,
		},
		{
			name: "one down",
			checkers: []mockHealthChecker{
				{name: "postgres", status: entities.ComponentStatus{Name: "postgres", Status: entities.HealthStatusUp}},
				{name: "redis", status: entities.ComponentStatus{Name: "redis", Status: entities.HealthStatusDown, Error: "connection refused"}},
			},
			wantHealthy: false,
			wantStatus:  entities.HealthStatusDown,
		},
		{
			name: "all down",
			checkers: []mockHealthChecker{
				{name: "postgres", status: entities.ComponentStatus{Name: "postgres", Status: entities.HealthStatusDown}},
				{name: "redis", status: entities.ComponentStatus{Name: "redis", Status: entities.HealthStatusDown}},
			},
			wantHealthy: false,
			wantStatus:  entities.HealthStatusDown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkers := make([]ports.HealthChecker, len(tt.checkers))
			for i := range tt.checkers {
				checkers[i] = &tt.checkers[i]
			}

			handler := NewCheckHealthHandler(checkers...)
			state := handler.Handle(context.Background())

			if state.IsHealthy() != tt.wantHealthy {
				t.Errorf("IsHealthy() = %v, want %v", state.IsHealthy(), tt.wantHealthy)
			}
			if state.Status != tt.wantStatus {
				t.Errorf("Status = %q, want %q", state.Status, tt.wantStatus)
			}
			if len(state.Components) != len(tt.checkers) {
				t.Errorf("len(Components) = %d, want %d", len(state.Components), len(tt.checkers))
			}
		})
	}
}

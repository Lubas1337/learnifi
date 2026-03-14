package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/application/queries"
	"lubax.net/internal/domain/entities"
	"lubax.net/pkg/httputil"
)

type mockChecker struct {
	name   string
	status entities.ComponentStatus
}

func (m *mockChecker) Name() string { return m.name }

func (m *mockChecker) CheckHealth(_ context.Context) entities.ComponentStatus {
	return m.status
}

var _ ports.HealthChecker = (*mockChecker)(nil)

func TestHealthHandler_LivenessCheck(t *testing.T) {
	handler := NewHealthHandler(queries.NewCheckHealthHandler())

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/health/live", nil)
	w := httptest.NewRecorder()

	handler.LivenessCheck(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}

	var resp httputil.Response
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success {
		t.Error("expected success=true")
	}
}

func TestHealthHandler_ReadinessCheck(t *testing.T) {
	tests := []struct {
		name       string
		checkers   []*mockChecker
		wantStatus int
	}{
		{
			name: "all healthy",
			checkers: []*mockChecker{
				{name: "pg", status: entities.ComponentStatus{Name: "pg", Status: entities.HealthStatusUp}},
				{name: "redis", status: entities.ComponentStatus{Name: "redis", Status: entities.HealthStatusUp}},
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "one unhealthy",
			checkers: []*mockChecker{
				{name: "pg", status: entities.ComponentStatus{Name: "pg", Status: entities.HealthStatusUp}},
				{name: "redis", status: entities.ComponentStatus{Name: "redis", Status: entities.HealthStatusDown, Error: "down"}},
			},
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name:       "no checkers",
			checkers:   nil,
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkers := make([]ports.HealthChecker, len(tt.checkers))
			for i, c := range tt.checkers {
				checkers[i] = c
			}

			checkHealth := queries.NewCheckHealthHandler(checkers...)
			handler := NewHealthHandler(checkHealth)

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/health/ready", nil)
			w := httptest.NewRecorder()

			handler.ReadinessCheck(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}

package entities

import "testing"

func TestHealthState_IsHealthy(t *testing.T) {
	tests := []struct {
		name       string
		components []ComponentStatus
		want       bool
	}{
		{
			name:       "no components",
			components: nil,
			want:       true,
		},
		{
			name: "all up",
			components: []ComponentStatus{
				{Name: "postgres", Status: HealthStatusUp},
				{Name: "redis", Status: HealthStatusUp},
			},
			want: true,
		},
		{
			name: "one down",
			components: []ComponentStatus{
				{Name: "postgres", Status: HealthStatusUp},
				{Name: "redis", Status: HealthStatusDown, Error: "connection refused"},
			},
			want: false,
		},
		{
			name: "all down",
			components: []ComponentStatus{
				{Name: "postgres", Status: HealthStatusDown, Error: "timeout"},
				{Name: "redis", Status: HealthStatusDown, Error: "connection refused"},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := HealthState{Components: tt.components}
			if got := h.IsHealthy(); got != tt.want {
				t.Errorf("IsHealthy() = %v, want %v", got, tt.want)
			}
		})
	}
}

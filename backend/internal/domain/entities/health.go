package entities

type HealthStatus string

const (
	HealthStatusUp   HealthStatus = "up"
	HealthStatusDown HealthStatus = "down"
)

type ComponentStatus struct {
	Name   string       `json:"name"`
	Status HealthStatus `json:"status"`
	Error  string       `json:"error,omitempty"`
}

type HealthState struct {
	Status     HealthStatus      `json:"status"`
	Components []ComponentStatus `json:"components"`
}

func (h HealthState) IsHealthy() bool {
	for _, c := range h.Components {
		if c.Status == HealthStatusDown {
			return false
		}
	}
	return true
}

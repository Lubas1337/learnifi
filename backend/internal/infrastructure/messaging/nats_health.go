package messaging

import (
	"context"

	"github.com/nats-io/nats.go"

	"lubax.net/internal/domain/entities"
)

type NATSHealthChecker struct {
	conn *nats.Conn
}

func NewNATSHealthChecker(conn *nats.Conn) *NATSHealthChecker {
	return &NATSHealthChecker{conn: conn}
}

func (c *NATSHealthChecker) Name() string {
	return "nats"
}

func (c *NATSHealthChecker) CheckHealth(_ context.Context) entities.ComponentStatus {
	status := entities.ComponentStatus{
		Name:   c.Name(),
		Status: entities.HealthStatusUp,
	}

	if !c.conn.IsConnected() {
		status.Status = entities.HealthStatusDown
		status.Error = "not connected"
	}

	return status
}

package ports

import (
	"context"

	"lubax.net/internal/domain/entities"
)

type HealthChecker interface {
	Name() string
	CheckHealth(ctx context.Context) entities.ComponentStatus
}

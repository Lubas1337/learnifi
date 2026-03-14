package persistence

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"lubax.net/internal/domain/entities"
)

type PostgresHealthChecker struct {
	pool *pgxpool.Pool
}

func NewPostgresHealthChecker(pool *pgxpool.Pool) *PostgresHealthChecker {
	return &PostgresHealthChecker{pool: pool}
}

func (c *PostgresHealthChecker) Name() string {
	return "postgres"
}

func (c *PostgresHealthChecker) CheckHealth(ctx context.Context) entities.ComponentStatus {
	status := entities.ComponentStatus{
		Name:   c.Name(),
		Status: entities.HealthStatusUp,
	}

	if err := c.pool.Ping(ctx); err != nil {
		status.Status = entities.HealthStatusDown
		status.Error = err.Error()
	}

	return status
}

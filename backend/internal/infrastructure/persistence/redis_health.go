package persistence

import (
	"context"

	"github.com/redis/go-redis/v9"

	"lubax.net/internal/domain/entities"
)

type RedisHealthChecker struct {
	client *redis.Client
}

func NewRedisHealthChecker(client *redis.Client) *RedisHealthChecker {
	return &RedisHealthChecker{client: client}
}

func (c *RedisHealthChecker) Name() string {
	return "redis"
}

func (c *RedisHealthChecker) CheckHealth(ctx context.Context) entities.ComponentStatus {
	status := entities.ComponentStatus{
		Name:   c.Name(),
		Status: entities.HealthStatusUp,
	}

	if err := c.client.Ping(ctx).Err(); err != nil {
		status.Status = entities.HealthStatusDown
		status.Error = err.Error()
	}

	return status
}

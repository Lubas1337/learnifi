package persistence

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"lubax.net/internal/domain/entities"
)

// DeviceTokenPostgres реализует repositories.DeviceTokenRepository через PostgreSQL.
type DeviceTokenPostgres struct {
	pool *pgxpool.Pool
}

// NewDeviceTokenPostgres создаёт DeviceTokenPostgres.
func NewDeviceTokenPostgres(pool *pgxpool.Pool) *DeviceTokenPostgres {
	return &DeviceTokenPostgres{pool: pool}
}

func (r *DeviceTokenPostgres) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entities.DeviceToken, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, token, platform, environment, created_at, updated_at
		FROM device_tokens
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("device_token.find_by_user_id: %w", err)
	}
	defer rows.Close()

	var tokens []*entities.DeviceToken
	for rows.Next() {
		var dt entities.DeviceToken
		if err := rows.Scan(
			&dt.ID, &dt.UserID, &dt.Token, &dt.Platform,
			&dt.Environment, &dt.CreatedAt, &dt.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("device_token.find_by_user_id: scan: %w", err)
		}
		tokens = append(tokens, &dt)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("device_token.find_by_user_id: rows: %w", err)
	}
	return tokens, nil
}

func (r *DeviceTokenPostgres) Upsert(ctx context.Context, dt *entities.DeviceToken) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO device_tokens (id, user_id, token, platform, environment, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (token) DO UPDATE SET user_id = $2, updated_at = $7
	`, dt.ID, dt.UserID, dt.Token, dt.Platform, dt.Environment, dt.CreatedAt, dt.UpdatedAt)
	if err != nil {
		return fmt.Errorf("device_token.upsert: %w", err)
	}
	return nil
}

func (r *DeviceTokenPostgres) DeleteByToken(ctx context.Context, token string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM device_tokens WHERE token = $1`, token)
	if err != nil {
		return fmt.Errorf("device_token.delete_by_token: %w", err)
	}
	return nil
}

// Compile-time interface verification.
var (
	_ interface {
		FindByUserID(context.Context, uuid.UUID) ([]*entities.DeviceToken, error)
		Upsert(context.Context, *entities.DeviceToken) error
		DeleteByToken(context.Context, string) error
	} = (*DeviceTokenPostgres)(nil)
)

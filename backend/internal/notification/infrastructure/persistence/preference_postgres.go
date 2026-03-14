package persistence

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"lubax.net/internal/domain/entities"
)

// PreferencePostgres реализует repositories.PreferenceRepository через PostgreSQL.
type PreferencePostgres struct {
	pool *pgxpool.Pool
}

// NewPreferencePostgres создаёт PreferencePostgres.
func NewPreferencePostgres(pool *pgxpool.Pool) *PreferencePostgres {
	return &PreferencePostgres{pool: pool}
}

func (r *PreferencePostgres) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entities.NotificationPreference, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, type, channel, enabled, created_at, updated_at
		FROM notification_preferences
		WHERE user_id = $1
		ORDER BY type, channel
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("preference.find_by_user_id: %w", err)
	}
	defer rows.Close()

	var prefs []*entities.NotificationPreference
	for rows.Next() {
		var p entities.NotificationPreference
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.Type, &p.Channel,
			&p.Enabled, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("preference.find_by_user_id: scan: %w", err)
		}
		prefs = append(prefs, &p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("preference.find_by_user_id: rows: %w", err)
	}
	return prefs, nil
}

func (r *PreferencePostgres) FindByUserAndType(ctx context.Context, userID uuid.UUID, notifType entities.NotificationType) ([]*entities.NotificationPreference, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, type, channel, enabled, created_at, updated_at
		FROM notification_preferences
		WHERE user_id = $1 AND type = $2
		ORDER BY channel
	`, userID, notifType)
	if err != nil {
		return nil, fmt.Errorf("preference.find_by_user_and_type: %w", err)
	}
	defer rows.Close()

	var prefs []*entities.NotificationPreference
	for rows.Next() {
		var p entities.NotificationPreference
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.Type, &p.Channel,
			&p.Enabled, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("preference.find_by_user_and_type: scan: %w", err)
		}
		prefs = append(prefs, &p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("preference.find_by_user_and_type: rows: %w", err)
	}
	return prefs, nil
}

func (r *PreferencePostgres) Upsert(ctx context.Context, pref *entities.NotificationPreference) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO notification_preferences (id, user_id, type, channel, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, type, channel) DO UPDATE SET enabled = $5, updated_at = $7
	`, pref.ID, pref.UserID, pref.Type, pref.Channel,
		pref.Enabled, pref.CreatedAt, pref.UpdatedAt)
	if err != nil {
		return fmt.Errorf("preference.upsert: %w", err)
	}
	return nil
}

// Compile-time interface verification.
var (
	_ interface {
		FindByUserID(context.Context, uuid.UUID) ([]*entities.NotificationPreference, error)
		FindByUserAndType(context.Context, uuid.UUID, entities.NotificationType) ([]*entities.NotificationPreference, error)
		Upsert(context.Context, *entities.NotificationPreference) error
	} = (*PreferencePostgres)(nil)
)

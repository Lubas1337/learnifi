package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
)

// SessionPostgres реализует repositories.SessionRepository через PostgreSQL.
type SessionPostgres struct {
	pool *pgxpool.Pool
}

// NewSessionPostgres создаёт SessionPostgres.
func NewSessionPostgres(pool *pgxpool.Pool) *SessionPostgres {
	return &SessionPostgres{pool: pool}
}

func (r *SessionPostgres) Create(ctx context.Context, session *entities.Session) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO sessions (id, user_id, refresh_token_hash, family_id, device_info, revoked, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, session.ID, session.UserID, session.RefreshTokenHash, session.FamilyID,
		session.DeviceInfo, session.Revoked, session.ExpiresAt, session.CreatedAt)
	if err != nil {
		return fmt.Errorf("session.create: %w", err)
	}
	return nil
}

func (r *SessionPostgres) FindByID(ctx context.Context, id uuid.UUID) (*entities.Session, error) {
	var s entities.Session
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, refresh_token_hash, family_id, device_info, revoked, expires_at, created_at
		FROM sessions WHERE id = $1
	`, id).Scan(
		&s.ID, &s.UserID, &s.RefreshTokenHash, &s.FamilyID,
		&s.DeviceInfo, &s.Revoked, &s.ExpiresAt, &s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.NewDomainError("session.find_by_id", domainerrors.ErrNotFound)
		}
		return nil, fmt.Errorf("session.find_by_id: %w", err)
	}
	return &s, nil
}

func (r *SessionPostgres) RevokeByID(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE sessions SET revoked = true WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("session.revoke_by_id: %w", err)
	}
	return nil
}

func (r *SessionPostgres) RevokeByFamily(ctx context.Context, familyID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE sessions SET revoked = true WHERE family_id = $1`, familyID)
	if err != nil {
		return fmt.Errorf("session.revoke_by_family: %w", err)
	}
	return nil
}

func (r *SessionPostgres) RevokeAllByUser(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE sessions SET revoked = true WHERE user_id = $1`, userID)
	if err != nil {
		return fmt.Errorf("session.revoke_all_by_user: %w", err)
	}
	return nil
}

func (r *SessionPostgres) DeleteExpired(ctx context.Context) (int64, error) {
	tag, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at < NOW()`)
	if err != nil {
		return 0, fmt.Errorf("session.delete_expired: %w", err)
	}
	return tag.RowsAffected(), nil
}

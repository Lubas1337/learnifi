package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
)

// VerificationTokenPostgres реализует VerificationTokenRepository.
type VerificationTokenPostgres struct {
	pool *pgxpool.Pool
}

// NewVerificationTokenPostgres создаёт VerificationTokenPostgres.
func NewVerificationTokenPostgres(pool *pgxpool.Pool) *VerificationTokenPostgres {
	return &VerificationTokenPostgres{pool: pool}
}

func (r *VerificationTokenPostgres) Create(ctx context.Context, token *entities.VerificationToken) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO verification_tokens (id, user_id, token, type, used, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, token.ID, token.UserID, token.Token, token.Type, token.Used, token.ExpiresAt, token.CreatedAt)
	if err != nil {
		return fmt.Errorf("verification_token.create: %w", err)
	}
	return nil
}

func (r *VerificationTokenPostgres) FindByToken(ctx context.Context, token string, tokenType entities.TokenType) (*entities.VerificationToken, error) {
	var vt entities.VerificationToken
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, token, type, used, expires_at, created_at
		FROM verification_tokens WHERE token = $1 AND type = $2
	`, token, tokenType).Scan(
		&vt.ID, &vt.UserID, &vt.Token, &vt.Type, &vt.Used, &vt.ExpiresAt, &vt.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.NewDomainError("verification_token.find", domainerrors.ErrNotFound)
		}
		return nil, fmt.Errorf("verification_token.find: %w", err)
	}
	return &vt, nil
}

func (r *VerificationTokenPostgres) MarkUsed(ctx context.Context, token string) error {
	_, err := r.pool.Exec(ctx, `UPDATE verification_tokens SET used = true WHERE token = $1`, token)
	if err != nil {
		return fmt.Errorf("verification_token.mark_used: %w", err)
	}
	return nil
}

func (r *VerificationTokenPostgres) DeleteExpired(ctx context.Context) (int64, error) {
	tag, err := r.pool.Exec(ctx, `DELETE FROM verification_tokens WHERE expires_at < NOW()`)
	if err != nil {
		return 0, fmt.Errorf("verification_token.delete_expired: %w", err)
	}
	return tag.RowsAffected(), nil
}

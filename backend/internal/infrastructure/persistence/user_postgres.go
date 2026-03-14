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

// UserPostgres реализует repositories.UserRepository через PostgreSQL.
type UserPostgres struct {
	pool *pgxpool.Pool
}

// NewUserPostgres создаёт UserPostgres.
func NewUserPostgres(pool *pgxpool.Pool) *UserPostgres {
	return &UserPostgres{pool: pool}
}

func (r *UserPostgres) FindByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	var u entities.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, email, password_hash, role, email_verified, provider, provider_id, created_at, updated_at
		FROM users WHERE id = $1
	`, id).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.EmailVerified,
		&u.Provider, &u.ProviderID, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.NewDomainError("user.find_by_id", domainerrors.ErrNotFound)
		}
		return nil, fmt.Errorf("user.find_by_id: %w", err)
	}
	return &u, nil
}

func (r *UserPostgres) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	var u entities.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, email, password_hash, role, email_verified, provider, provider_id, created_at, updated_at
		FROM users WHERE email = $1
	`, email).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.EmailVerified,
		&u.Provider, &u.ProviderID, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.NewDomainError("user.find_by_email", domainerrors.ErrNotFound)
		}
		return nil, fmt.Errorf("user.find_by_email: %w", err)
	}
	return &u, nil
}

func (r *UserPostgres) Create(ctx context.Context, user *entities.User) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, role, email_verified, provider, provider_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, user.ID, user.Email, user.PasswordHash, user.Role, user.EmailVerified,
		user.Provider, user.ProviderID, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("user.create: %w", err)
	}
	return nil
}

func (r *UserPostgres) Update(ctx context.Context, user *entities.User) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE users SET email = $2, password_hash = $3, role = $4, email_verified = $5,
		provider = $6, provider_id = $7, updated_at = $8
		WHERE id = $1
	`, user.ID, user.Email, user.PasswordHash, user.Role, user.EmailVerified,
		user.Provider, user.ProviderID, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("user.update: %w", err)
	}
	return nil
}

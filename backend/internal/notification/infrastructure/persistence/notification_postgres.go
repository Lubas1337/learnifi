package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
)

// NotificationPostgres реализует repositories.NotificationRepository через PostgreSQL.
type NotificationPostgres struct {
	pool *pgxpool.Pool
}

// NewNotificationPostgres создаёт NotificationPostgres.
func NewNotificationPostgres(pool *pgxpool.Pool) *NotificationPostgres {
	return &NotificationPostgres{pool: pool}
}

func (r *NotificationPostgres) FindByID(ctx context.Context, id uuid.UUID) (*entities.Notification, error) {
	var n entities.Notification
	var metadataBytes []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, channel, type, status, subject, body, metadata,
		       provider_ref, fail_reason, sent_at, read_at, created_at, updated_at
		FROM notifications WHERE id = $1
	`, id).Scan(
		&n.ID, &n.UserID, &n.Channel, &n.Type, &n.Status,
		&n.Subject, &n.Body, &metadataBytes,
		&n.ProviderRef, &n.FailReason, &n.SentAt, &n.ReadAt,
		&n.CreatedAt, &n.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerrors.NewDomainError("notification.find_by_id", domainerrors.ErrNotFound)
		}
		return nil, fmt.Errorf("notification.find_by_id: %w", err)
	}
	if metadataBytes != nil {
		if err := json.Unmarshal(metadataBytes, &n.Metadata); err != nil {
			return nil, fmt.Errorf("notification.find_by_id: unmarshal metadata: %w", err)
		}
	}
	return &n, nil
}

func (r *NotificationPostgres) FindByProviderRef(ctx context.Context, providerRef string) (*entities.Notification, error) {
	var n entities.Notification
	var metadataBytes []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, channel, type, status, subject, body, metadata,
		       provider_ref, fail_reason, sent_at, read_at, created_at, updated_at
		FROM notifications WHERE provider_ref = $1
	`, providerRef).Scan(
		&n.ID, &n.UserID, &n.Channel, &n.Type, &n.Status,
		&n.Subject, &n.Body, &metadataBytes,
		&n.ProviderRef, &n.FailReason, &n.SentAt, &n.ReadAt,
		&n.CreatedAt, &n.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("notification.find_by_provider_ref: %w", err)
	}
	if metadataBytes != nil {
		if err := json.Unmarshal(metadataBytes, &n.Metadata); err != nil {
			return nil, fmt.Errorf("notification.find_by_provider_ref: unmarshal metadata: %w", err)
		}
	}
	return &n, nil
}

func (r *NotificationPostgres) FindByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.Notification, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, channel, type, status, subject, body, metadata,
		       provider_ref, fail_reason, sent_at, read_at, created_at, updated_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("notification.find_by_user_id: %w", err)
	}
	defer rows.Close()

	var notifications []*entities.Notification
	for rows.Next() {
		var n entities.Notification
		var metadataBytes []byte
		if err := rows.Scan(
			&n.ID, &n.UserID, &n.Channel, &n.Type, &n.Status,
			&n.Subject, &n.Body, &metadataBytes,
			&n.ProviderRef, &n.FailReason, &n.SentAt, &n.ReadAt,
			&n.CreatedAt, &n.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("notification.find_by_user_id: scan: %w", err)
		}
		if metadataBytes != nil {
			if err := json.Unmarshal(metadataBytes, &n.Metadata); err != nil {
				return nil, fmt.Errorf("notification.find_by_user_id: unmarshal metadata: %w", err)
			}
		}
		notifications = append(notifications, &n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("notification.find_by_user_id: rows: %w", err)
	}
	return notifications, nil
}

func (r *NotificationPostgres) CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM notifications WHERE user_id = $1
	`, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("notification.count_by_user_id: %w", err)
	}
	return count, nil
}

func (r *NotificationPostgres) CountUnreadByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM notifications
		WHERE user_id = $1 AND status NOT IN ('read', 'failed')
	`, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("notification.count_unread_by_user_id: %w", err)
	}
	return count, nil
}

func (r *NotificationPostgres) Create(ctx context.Context, notification *entities.Notification) error {
	var metadataBytes []byte
	if notification.Metadata != nil {
		var err error
		metadataBytes, err = json.Marshal(notification.Metadata)
		if err != nil {
			return fmt.Errorf("notification.create: marshal metadata: %w", err)
		}
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO notifications (id, user_id, channel, type, status, subject, body, metadata,
		                           provider_ref, fail_reason, sent_at, read_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, notification.ID, notification.UserID, notification.Channel, notification.Type,
		notification.Status, notification.Subject, notification.Body, metadataBytes,
		notification.ProviderRef, notification.FailReason, notification.SentAt, notification.ReadAt,
		notification.CreatedAt, notification.UpdatedAt)
	if err != nil {
		return fmt.Errorf("notification.create: %w", err)
	}
	return nil
}

func (r *NotificationPostgres) Update(ctx context.Context, notification *entities.Notification) error {
	var metadataBytes []byte
	if notification.Metadata != nil {
		var err error
		metadataBytes, err = json.Marshal(notification.Metadata)
		if err != nil {
			return fmt.Errorf("notification.update: marshal metadata: %w", err)
		}
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE notifications SET channel = $2, type = $3, status = $4, subject = $5, body = $6,
		       metadata = $7, provider_ref = $8, fail_reason = $9, sent_at = $10, read_at = $11,
		       updated_at = $12
		WHERE id = $1
	`, notification.ID, notification.Channel, notification.Type, notification.Status,
		notification.Subject, notification.Body, metadataBytes,
		notification.ProviderRef, notification.FailReason, notification.SentAt, notification.ReadAt,
		notification.UpdatedAt)
	if err != nil {
		return fmt.Errorf("notification.update: %w", err)
	}
	return nil
}

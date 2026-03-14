package repositories

import (
	"context"

	"lubax.net/internal/domain/entities"
)

// VerificationTokenRepository определяет контракт для хранения верификационных токенов.
type VerificationTokenRepository interface {
	Create(ctx context.Context, token *entities.VerificationToken) error
	FindByToken(ctx context.Context, token string, tokenType entities.TokenType) (*entities.VerificationToken, error)
	MarkUsed(ctx context.Context, token string) error
	DeleteExpired(ctx context.Context) (int64, error)
}

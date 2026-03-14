package ports

import "context"

// EmailSender определяет контракт для отправки email.
type EmailSender interface {
	SendVerification(ctx context.Context, to, token string) error
	SendPasswordReset(ctx context.Context, to, token string) error
}

package ports

import (
	"context"

	"lubax.net/internal/domain/entities"
)

// OAuthUserInfo содержит данные пользователя от OAuth провайдера.
type OAuthUserInfo struct {
	ProviderID string
	Email      string
	Name       string
	Provider   entities.AuthProvider
}

// OAuthProvider определяет контракт для OAuth2 провайдера.
type OAuthProvider interface {
	AuthURL(state string) string
	Exchange(ctx context.Context, code string) (*OAuthUserInfo, error)
	Provider() entities.AuthProvider
}

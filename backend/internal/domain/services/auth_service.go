package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
	"lubax.net/internal/domain/repositories"
)

// AuthService — доменный сервис авторизации.
type AuthService struct {
	users  repositories.UserRepository
	hasher ports.PasswordHasher
}

// NewAuthService создаёт AuthService.
func NewAuthService(users repositories.UserRepository, hasher ports.PasswordHasher) *AuthService {
	return &AuthService{
		users:  users,
		hasher: hasher,
	}
}

// Register создаёт нового пользователя с email/password.
func (s *AuthService) Register(ctx context.Context, creds entities.Credentials) (*entities.User, error) {
	existing, err := s.users.FindByEmail(ctx, creds.Email)
	if err != nil && !isDomainNotFound(err) {
		return nil, fmt.Errorf("auth.register find email: %w", err)
	}
	if existing != nil {
		return nil, domainerrors.NewDomainError("auth.register", domainerrors.ErrAlreadyExists)
	}

	hash, err := s.hasher.Hash(creds.Password)
	if err != nil {
		return nil, fmt.Errorf("auth.register hash: %w", err)
	}

	user := entities.NewUser(creds.Email, hash)
	if err := s.users.Create(ctx, &user); err != nil {
		return nil, fmt.Errorf("auth.register create: %w", err)
	}

	return &user, nil
}

// Authenticate проверяет email/password и возвращает пользователя.
func (s *AuthService) Authenticate(ctx context.Context, email, password string) (*entities.User, error) {
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if isDomainNotFound(err) {
			return nil, domainerrors.NewDomainError("auth.authenticate", domainerrors.ErrInvalidCredentials)
		}
		return nil, fmt.Errorf("auth.authenticate find: %w", err)
	}

	if !user.HasPassword() {
		return nil, domainerrors.NewDomainError("auth.authenticate", domainerrors.ErrInvalidCredentials)
	}

	if err := s.hasher.Verify(password, user.PasswordHash); err != nil {
		return nil, domainerrors.NewDomainError("auth.authenticate", domainerrors.ErrInvalidCredentials)
	}

	return user, nil
}

// GetUser возвращает пользователя по ID.
func (s *AuthService) GetUser(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	user, err := s.users.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("auth.get_user: %w", err)
	}
	return user, nil
}

func isDomainNotFound(err error) bool {
	var de *domainerrors.DomainError
	if errors.As(err, &de) {
		return errors.Is(de.Err, domainerrors.ErrNotFound)
	}
	return errors.Is(err, domainerrors.ErrNotFound)
}

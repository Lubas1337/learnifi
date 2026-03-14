package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"lubax.net/internal/application/ports"
	domainerrors "lubax.net/internal/domain/errors"
)

const refreshTokenBytes = 32

// JWTService реализует ports.TokenService через golang-jwt/jwt v5.
type JWTService struct {
	secret   []byte
	tokenTTL time.Duration
}

// NewJWTService создаёт JWTService.
func NewJWTService(secret string, accessTokenTTL time.Duration) *JWTService {
	return &JWTService{
		secret:   []byte(secret),
		tokenTTL: accessTokenTTL,
	}
}

// GenerateAccessToken создаёт JWT access token.
func (s *JWTService) GenerateAccessToken(userID uuid.UUID, role string) (string, time.Duration, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":  userID.String(),
		"role": role,
		"iat":  now.Unix(),
		"exp":  now.Add(s.tokenTTL).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", 0, fmt.Errorf("jwt sign: %w", err)
	}

	return signed, s.tokenTTL, nil
}

// ValidateAccessToken парсит и валидирует JWT access token.
func (s *JWTService) ValidateAccessToken(tokenStr string) (*ports.Claims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, domainerrors.NewDomainError("jwt.validate", domainerrors.ErrTokenExpired)
		}
		return nil, domainerrors.NewDomainError("jwt.validate", domainerrors.ErrUnauthorized)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, domainerrors.NewDomainError("jwt.validate", domainerrors.ErrUnauthorized)
	}

	sub, _ := claims.GetSubject()
	userID, err := uuid.Parse(sub)
	if err != nil {
		return nil, domainerrors.NewDomainError("jwt.validate", domainerrors.ErrUnauthorized)
	}

	role, _ := claims["role"].(string)

	return &ports.Claims{
		UserID: userID,
		Role:   role,
	}, nil
}

// GenerateRefreshToken создаёт криптографически безопасный opaque refresh token.
// Возвращает plain-текст (для клиента) и hash (для хранения в БД).
func (s *JWTService) GenerateRefreshToken() (string, string, error) {
	b := make([]byte, refreshTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}
	plain := hex.EncodeToString(b)
	return plain, hashToken(plain), nil
}

// HashRefreshToken хеширует refresh token для сравнения.
func (s *JWTService) HashRefreshToken(plain string) string {
	return hashToken(plain)
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

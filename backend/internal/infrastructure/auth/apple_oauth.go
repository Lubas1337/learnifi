package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/MicahParks/keyfunc/v3"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
)

const (
	appleAuthURL  = "https://appleid.apple.com/auth/authorize"
	appleTokenURL = "https://appleid.apple.com/auth/token"
	appleJWKSURL  = "https://appleid.apple.com/auth/keys"
)

// AppleOAuth реализует ports.OAuthProvider для Apple Sign In.
type AppleOAuth struct {
	clientID     string
	clientSecret string
	redirectURL  string
	httpClient   *http.Client
}

// NewAppleOAuth создаёт AppleOAuth.
func NewAppleOAuth(clientID, clientSecret, redirectURL string) *AppleOAuth {
	return &AppleOAuth{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
	}
}

func (a *AppleOAuth) AuthURL(state string) string {
	params := url.Values{
		"client_id":     {a.clientID},
		"redirect_uri":  {a.redirectURL},
		"response_type": {"code"},
		"scope":         {"email name"},
		"state":         {state},
		"response_mode": {"form_post"},
	}
	return appleAuthURL + "?" + params.Encode()
}

func (a *AppleOAuth) Exchange(ctx context.Context, code string) (*ports.OAuthUserInfo, error) {
	form := url.Values{
		"client_id":     {a.clientID},
		"client_secret": {a.clientSecret},
		"code":          {code},
		"grant_type":    {"authorization_code"},
		"redirect_uri":  {a.redirectURL},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, appleTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("apple create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("apple exchange: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("apple read body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("apple token status %d: %s", resp.StatusCode, body)
	}

	var tokenResp struct {
		IDToken string `json:"id_token"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("apple parse token: %w", err)
	}

	claims, err := a.verifyIDToken(ctx, tokenResp.IDToken)
	if err != nil {
		return nil, fmt.Errorf("apple verify id_token: %w", err)
	}

	sub, _ := claims["sub"].(string)
	email, _ := claims["email"].(string)

	return &ports.OAuthUserInfo{
		ProviderID: sub,
		Email:      email,
		Provider:   entities.AuthProviderApple,
	}, nil
}

func (a *AppleOAuth) Provider() entities.AuthProvider {
	return entities.AuthProviderApple
}

// verifyIDToken верифицирует Apple id_token через JWKS.
func (a *AppleOAuth) verifyIDToken(ctx context.Context, idToken string) (jwt.MapClaims, error) {
	k, err := keyfunc.NewJWKSetJSON(json.RawMessage(`{}`))
	if err != nil {
		return nil, fmt.Errorf("init keyfunc: %w", err)
	}

	// Fetch Apple JWKS.
	jwksReq, err := http.NewRequestWithContext(ctx, http.MethodGet, appleJWKSURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create jwks request: %w", err)
	}
	jwksResp, err := a.httpClient.Do(jwksReq)
	if err != nil {
		return nil, fmt.Errorf("fetch apple jwks: %w", err)
	}
	defer jwksResp.Body.Close()

	jwksBody, err := io.ReadAll(jwksResp.Body)
	if err != nil {
		return nil, fmt.Errorf("read jwks body: %w", err)
	}

	k, err = keyfunc.NewJWKSetJSON(jwksBody)
	if err != nil {
		return nil, fmt.Errorf("parse apple jwks: %w", err)
	}

	token, err := jwt.Parse(idToken, k.KeyfuncCtx(ctx),
		jwt.WithIssuer("https://appleid.apple.com"),
		jwt.WithAudience(a.clientID),
	)
	if err != nil {
		return nil, fmt.Errorf("verify id_token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid id_token claims")
	}

	return claims, nil
}

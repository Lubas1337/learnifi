package handlers

import (
	cryptoRand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"lubax.net/internal/application/commands"
	"lubax.net/internal/application/ports"
	"lubax.net/internal/application/queries"
	domainerrors "lubax.net/internal/domain/errors"
	"lubax.net/internal/infrastructure/http/middleware"
	"lubax.net/pkg/httputil"
)

// AuthHandler обрабатывает HTTP запросы авторизации.
type AuthHandler struct {
	register       *commands.RegisterUserHandler
	login          *commands.LoginUserHandler
	refresh        *commands.RefreshTokensHandler
	logout         *commands.LogoutUserHandler
	verifyEmail    *commands.VerifyEmailHandler
	forgotPassword *commands.ForgotPasswordHandler
	resetPassword  *commands.ResetPasswordHandler
	socialLogin    *commands.SocialLoginHandler
	getCurrentUser *queries.GetCurrentUserHandler
	oauthProviders map[string]ports.OAuthProvider
}

// NewAuthHandler создаёт AuthHandler.
func NewAuthHandler(
	register *commands.RegisterUserHandler,
	login *commands.LoginUserHandler,
	refresh *commands.RefreshTokensHandler,
	logout *commands.LogoutUserHandler,
	verifyEmail *commands.VerifyEmailHandler,
	forgotPassword *commands.ForgotPasswordHandler,
	resetPassword *commands.ResetPasswordHandler,
	socialLogin *commands.SocialLoginHandler,
	getCurrentUser *queries.GetCurrentUserHandler,
	oauthProviders map[string]ports.OAuthProvider,
) *AuthHandler {
	return &AuthHandler{
		register:       register,
		login:          login,
		refresh:        refresh,
		logout:         logout,
		verifyEmail:    verifyEmail,
		forgotPassword: forgotPassword,
		resetPassword:  resetPassword,
		socialLogin:    socialLogin,
		getCurrentUser: getCurrentUser,
		oauthProviders: oauthProviders,
	}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type verifyEmailRequest struct {
	Token string `json:"token"`
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

type resetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

// Register обрабатывает POST /auth/register.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		httputil.Error(w, http.StatusBadRequest, "email and password are required")
		return
	}

	pair, err := h.register.Handle(r.Context(), commands.RegisterUserInput{
		Email:      req.Email,
		Password:   req.Password,
		DeviceInfo: truncate(r.UserAgent(), 512),
	})
	if err != nil {
		writeAuthError(w, err)
		return
	}

	httputil.JSON(w, http.StatusCreated, pair)
}

// Login обрабатывает POST /auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		httputil.Error(w, http.StatusBadRequest, "email and password are required")
		return
	}

	pair, err := h.login.Handle(r.Context(), commands.LoginUserInput{
		Email:      req.Email,
		Password:   req.Password,
		DeviceInfo: truncate(r.UserAgent(), 512),
	})
	if err != nil {
		writeAuthError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, pair)
}

// Refresh обрабатывает POST /auth/refresh.
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.RefreshToken == "" {
		httputil.Error(w, http.StatusBadRequest, "refresh_token is required")
		return
	}

	// Формат: <session_id>.<token>
	sessionID, token, ok := parseRefreshToken(req.RefreshToken)
	if !ok {
		httputil.Error(w, http.StatusBadRequest, "invalid refresh token format")
		return
	}

	pair, err := h.refresh.Handle(r.Context(), commands.RefreshInput{
		SessionID:    sessionID,
		RefreshToken: token,
		DeviceInfo:   r.UserAgent(),
	})
	if err != nil {
		writeAuthError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, pair)
}

// Me обрабатывает GET /auth/me — возвращает текущего пользователя.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.getCurrentUser.Handle(r.Context(), userID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to get user")
		return
	}

	httputil.JSON(w, http.StatusOK, user)
}

// Logout обрабатывает POST /auth/logout.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := h.logout.Handle(r.Context(), userID); err != nil {
		httputil.Error(w, http.StatusInternalServerError, "logout failed")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

// VerifyEmail обрабатывает POST /auth/verify-email.
func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req verifyEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Token == "" {
		httputil.Error(w, http.StatusBadRequest, "token is required")
		return
	}

	if err := h.verifyEmail.Handle(r.Context(), req.Token); err != nil {
		writeAuthError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]string{"message": "email verified"})
}

// ForgotPassword обрабатывает POST /auth/forgot-password.
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" {
		httputil.Error(w, http.StatusBadRequest, "email is required")
		return
	}

	// Всегда 200 — не раскрываем существование аккаунта.
	_ = h.forgotPassword.Handle(r.Context(), req.Email)
	httputil.JSON(w, http.StatusOK, map[string]string{"message": "if account exists, reset email sent"})
}

// ResetPassword обрабатывает POST /auth/reset-password.
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Token == "" || req.NewPassword == "" {
		httputil.Error(w, http.StatusBadRequest, "token and new_password are required")
		return
	}

	if err := h.resetPassword.Handle(r.Context(), commands.ResetPasswordInput{
		Token:       req.Token,
		NewPassword: req.NewPassword,
	}); err != nil {
		writeAuthError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]string{"message": "password reset successful"})
}

// OAuthRedirect обрабатывает GET /auth/{provider} — редирект на OAuth провайдера.
func (h *AuthHandler) OAuthRedirect(w http.ResponseWriter, r *http.Request) {
	providerName := r.PathValue("provider")
	provider, ok := h.oauthProviders[providerName]
	if !ok {
		httputil.Error(w, http.StatusBadRequest, "unsupported provider")
		return
	}

	state, err := generateRandomHex(32)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/auth",
		MaxAge:   600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
	})

	http.Redirect(w, r, provider.AuthURL(state), http.StatusTemporaryRedirect)
}

// OAuthCallback обрабатывает GET /auth/{provider}/callback — обмен code на токены.
func (h *AuthHandler) OAuthCallback(w http.ResponseWriter, r *http.Request) {
	providerName := r.PathValue("provider")
	provider, ok := h.oauthProviders[providerName]
	if !ok {
		httputil.Error(w, http.StatusBadRequest, "unsupported provider")
		return
	}

	// Validate CSRF state.
	stateCookie, err := r.Cookie("oauth_state")
	if err != nil || stateCookie.Value == "" {
		httputil.Error(w, http.StatusBadRequest, "missing oauth state")
		return
	}
	if r.URL.Query().Get("state") != stateCookie.Value {
		httputil.Error(w, http.StatusBadRequest, "invalid oauth state")
		return
	}
	// Clear state cookie.
	http.SetCookie(w, &http.Cookie{Name: "oauth_state", Path: "/auth", MaxAge: -1})

	code := r.URL.Query().Get("code")
	if code == "" {
		httputil.Error(w, http.StatusBadRequest, "missing code parameter")
		return
	}

	userInfo, err := provider.Exchange(r.Context(), code)
	if err != nil {
		httputil.Error(w, http.StatusBadGateway, "oauth exchange failed")
		return
	}

	pair, err := h.socialLogin.Handle(r.Context(), userInfo, truncate(r.UserAgent(), 512))
	if err != nil {
		writeAuthError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, pair)
}

func generateRandomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := cryptoRand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

func parseRefreshToken(token string) (uuid.UUID, string, bool) {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return uuid.Nil, "", false
	}
	sessionID, err := uuid.Parse(parts[0])
	if err != nil {
		return uuid.Nil, "", false
	}
	return sessionID, parts[1], true
}

func writeAuthError(w http.ResponseWriter, err error) {
	var de *domainerrors.DomainError
	if errors.As(err, &de) {
		switch {
		case errors.Is(de.Err, domainerrors.ErrAlreadyExists):
			httputil.Error(w, http.StatusConflict, "user already exists")
		case errors.Is(de.Err, domainerrors.ErrInvalidCredentials):
			httputil.Error(w, http.StatusUnauthorized, "invalid credentials")
		case errors.Is(de.Err, domainerrors.ErrInvalidInput):
			httputil.Error(w, http.StatusBadRequest, de.Error())
		case errors.Is(de.Err, domainerrors.ErrPasswordTooShort):
			httputil.Error(w, http.StatusBadRequest, "password must be at least 8 characters")
		case errors.Is(de.Err, domainerrors.ErrPasswordTooLong):
			httputil.Error(w, http.StatusBadRequest, "password must be at most 72 characters")
		case errors.Is(de.Err, domainerrors.ErrTokenExpired):
			httputil.Error(w, http.StatusUnauthorized, "token expired")
		case errors.Is(de.Err, domainerrors.ErrTokenRevoked):
			httputil.Error(w, http.StatusUnauthorized, "token revoked")
		case errors.Is(de.Err, domainerrors.ErrUnauthorized):
			httputil.Error(w, http.StatusUnauthorized, "unauthorized")
		default:
			httputil.Error(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	httputil.Error(w, http.StatusInternalServerError, "internal error")
}

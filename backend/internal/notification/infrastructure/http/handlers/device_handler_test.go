package handlers_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"lubax.net/internal/domain/entities"
	"lubax.net/internal/notification/infrastructure/http/handlers"
)

// --- mock device token repository ---

type stubDeviceTokenRepo struct {
	findByUserIDFn  func(ctx context.Context, userID uuid.UUID) ([]*entities.DeviceToken, error)
	upsertFn        func(ctx context.Context, dt *entities.DeviceToken) error
	deleteByTokenFn func(ctx context.Context, token string) error
}

func (s *stubDeviceTokenRepo) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entities.DeviceToken, error) {
	if s.findByUserIDFn != nil {
		return s.findByUserIDFn(ctx, userID)
	}
	return nil, nil
}

func (s *stubDeviceTokenRepo) Upsert(ctx context.Context, dt *entities.DeviceToken) error {
	if s.upsertFn != nil {
		return s.upsertFn(ctx, dt)
	}
	return nil
}

func (s *stubDeviceTokenRepo) DeleteByToken(ctx context.Context, token string) error {
	if s.deleteByTokenFn != nil {
		return s.deleteByTokenFn(ctx, token)
	}
	return nil
}

func newDeviceHandler(repo *stubDeviceTokenRepo) *handlers.DeviceHandler {
	return handlers.NewDeviceHandler(repo, testLogger())
}

// --- tests ---

func TestRegisterDevice(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name       string
		body       any
		noAuth     bool
		setupRepo  func(*stubDeviceTokenRepo)
		wantStatus int
		wantErr    string
	}{
		{
			name: "success with default environment",
			body: map[string]string{
				"token":    "device-token-123",
				"platform": "ios",
			},
			setupRepo:  func(_ *stubDeviceTokenRepo) {},
			wantStatus: http.StatusCreated,
		},
		{
			name: "success with explicit environment",
			body: map[string]string{
				"token":       "device-token-456",
				"platform":    "android",
				"environment": "sandbox",
			},
			setupRepo:  func(_ *stubDeviceTokenRepo) {},
			wantStatus: http.StatusCreated,
		},
		{
			name: "missing token",
			body: map[string]string{
				"platform": "ios",
			},
			setupRepo:  func(_ *stubDeviceTokenRepo) {},
			wantStatus: http.StatusBadRequest,
			wantErr:    "token is required",
		},
		{
			name: "invalid platform",
			body: map[string]string{
				"token":    "device-token-789",
				"platform": "windows",
			},
			setupRepo:  func(_ *stubDeviceTokenRepo) {},
			wantStatus: http.StatusBadRequest,
			wantErr:    "platform must be ios or android",
		},
		{
			name: "missing platform",
			body: map[string]string{
				"token": "device-token-789",
			},
			setupRepo:  func(_ *stubDeviceTokenRepo) {},
			wantStatus: http.StatusBadRequest,
			wantErr:    "platform must be ios or android",
		},
		{
			name:       "unauthorized",
			body:       map[string]string{"token": "t", "platform": "ios"},
			noAuth:     true,
			setupRepo:  func(_ *stubDeviceTokenRepo) {},
			wantStatus: http.StatusUnauthorized,
			wantErr:    "unauthorized",
		},
		{
			name: "upsert error",
			body: map[string]string{
				"token":    "device-token-err",
				"platform": "ios",
			},
			setupRepo: func(r *stubDeviceTokenRepo) {
				r.upsertFn = func(_ context.Context, _ *entities.DeviceToken) error {
					return fmt.Errorf("db error")
				}
			},
			wantStatus: http.StatusInternalServerError,
			wantErr:    "internal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubDeviceTokenRepo{}
			tt.setupRepo(repo)
			h := newDeviceHandler(repo)

			req := httptest.NewRequest(http.MethodPost, "/devices", marshalBody(t, tt.body))
			req.Header.Set("Content-Type", "application/json")

			if !tt.noAuth {
				req = req.WithContext(withUserID(req.Context(), userID))
			}

			rec := httptest.NewRecorder()
			h.RegisterDevice(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			if tt.wantErr != "" {
				var resp map[string]string
				decodeResponse(t, rec, &resp)
				if resp["error"] != tt.wantErr {
					t.Errorf("error = %q, want %q", resp["error"], tt.wantErr)
				}
			}

			if tt.wantStatus == http.StatusCreated {
				var resp struct {
					ID    string `json:"id"`
					Token string `json:"token"`
				}
				decodeResponse(t, rec, &resp)
				if resp.ID == "" {
					t.Error("expected non-empty id")
				}
				if resp.Token == "" {
					t.Error("expected non-empty token")
				}
			}
		})
	}
}

func TestListDevices(t *testing.T) {
	userID := uuid.New()
	now := time.Now()

	tests := []struct {
		name       string
		setupRepo  func(*stubDeviceTokenRepo)
		wantStatus int
		wantLen    int
	}{
		{
			name: "success with devices",
			setupRepo: func(r *stubDeviceTokenRepo) {
				r.findByUserIDFn = func(_ context.Context, _ uuid.UUID) ([]*entities.DeviceToken, error) {
					return []*entities.DeviceToken{
						{
							ID:          uuid.New(),
							UserID:      userID,
							Token:       "token-1",
							Platform:    entities.PlatformIOS,
							Environment: entities.APNsProduction,
							CreatedAt:   now,
							UpdatedAt:   now,
						},
						{
							ID:          uuid.New(),
							UserID:      userID,
							Token:       "token-2",
							Platform:    entities.PlatformAndroid,
							Environment: entities.APNsSandbox,
							CreatedAt:   now,
							UpdatedAt:   now,
						},
					}, nil
				}
			},
			wantStatus: http.StatusOK,
			wantLen:    2,
		},
		{
			name: "empty list",
			setupRepo: func(r *stubDeviceTokenRepo) {
				r.findByUserIDFn = func(_ context.Context, _ uuid.UUID) ([]*entities.DeviceToken, error) {
					return nil, nil
				}
			},
			wantStatus: http.StatusOK,
			wantLen:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubDeviceTokenRepo{}
			tt.setupRepo(repo)
			h := newDeviceHandler(repo)

			req := httptest.NewRequest(http.MethodGet, "/devices", nil)
			req = req.WithContext(withUserID(req.Context(), userID))

			rec := httptest.NewRecorder()
			h.ListDevices(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			var resp struct {
				Data []json.RawMessage `json:"data"`
			}
			decodeResponse(t, rec, &resp)

			if len(resp.Data) != tt.wantLen {
				t.Errorf("data len = %d, want %d", len(resp.Data), tt.wantLen)
			}

			if tt.wantLen > 0 {
				var device struct {
					ID          string `json:"id"`
					Token       string `json:"token"`
					Platform    string `json:"platform"`
					Environment string `json:"environment"`
					CreatedAt   string `json:"created_at"`
				}
				if err := json.Unmarshal(resp.Data[0], &device); err != nil {
					t.Fatalf("unmarshal device: %v", err)
				}
				if device.Token != "token-1" {
					t.Errorf("token = %q, want token-1", device.Token)
				}
				if device.Platform != "ios" {
					t.Errorf("platform = %q, want ios", device.Platform)
				}
			}
		})
	}
}

func TestDeleteDevice(t *testing.T) {
	tests := []struct {
		name       string
		token      string
		setupRepo  func(*stubDeviceTokenRepo)
		wantStatus int
		wantErr    string
	}{
		{
			name:       "success",
			token:      "device-token-to-delete",
			setupRepo:  func(_ *stubDeviceTokenRepo) {},
			wantStatus: http.StatusNoContent,
		},
		{
			name:  "delete error",
			token: "device-token-err",
			setupRepo: func(r *stubDeviceTokenRepo) {
				r.deleteByTokenFn = func(_ context.Context, _ string) error {
					return fmt.Errorf("db error")
				}
			},
			wantStatus: http.StatusInternalServerError,
			wantErr:    "internal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubDeviceTokenRepo{}
			tt.setupRepo(repo)
			h := newDeviceHandler(repo)

			req := httptest.NewRequest(http.MethodDelete, "/devices/"+tt.token, nil)
			req = req.WithContext(withUserID(req.Context(), uuid.New()))

			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("token", tt.token)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			rec := httptest.NewRecorder()
			h.DeleteDevice(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantErr != "" {
				var resp map[string]string
				decodeResponse(t, rec, &resp)
				if resp["error"] != tt.wantErr {
					t.Errorf("error = %q, want %q", resp["error"], tt.wantErr)
				}
			}
		})
	}
}

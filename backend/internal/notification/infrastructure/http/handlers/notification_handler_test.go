package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
	domainerrors "lubax.net/internal/domain/errors"
	"lubax.net/internal/infrastructure/http/middleware"
	"lubax.net/internal/notification/application/commands"
	"lubax.net/internal/notification/application/queries"
	"lubax.net/internal/notification/infrastructure/http/handlers"
)

// --- mock repositories ---

type stubNotificationRepo struct {
	findByIDFn         func(ctx context.Context, id uuid.UUID) (*entities.Notification, error)
	findByProviderRef  func(ctx context.Context, ref string) (*entities.Notification, error)
	findByUserIDFn     func(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.Notification, error)
	countByUserIDFn    func(ctx context.Context, userID uuid.UUID) (int64, error)
	createFn           func(ctx context.Context, n *entities.Notification) error
	updateFn           func(ctx context.Context, n *entities.Notification) error
}

func (s *stubNotificationRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.Notification, error) {
	if s.findByIDFn != nil {
		return s.findByIDFn(ctx, id)
	}
	return nil, nil
}

func (s *stubNotificationRepo) FindByProviderRef(ctx context.Context, ref string) (*entities.Notification, error) {
	if s.findByProviderRef != nil {
		return s.findByProviderRef(ctx, ref)
	}
	return nil, nil
}

func (s *stubNotificationRepo) FindByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.Notification, error) {
	if s.findByUserIDFn != nil {
		return s.findByUserIDFn(ctx, userID, limit, offset)
	}
	return nil, nil
}

func (s *stubNotificationRepo) CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	if s.countByUserIDFn != nil {
		return s.countByUserIDFn(ctx, userID)
	}
	return 0, nil
}

func (s *stubNotificationRepo) Create(ctx context.Context, n *entities.Notification) error {
	if s.createFn != nil {
		return s.createFn(ctx, n)
	}
	return nil
}

func (s *stubNotificationRepo) Update(ctx context.Context, n *entities.Notification) error {
	if s.updateFn != nil {
		return s.updateFn(ctx, n)
	}
	return nil
}

type stubPreferenceRepo struct {
	findByUserIDFn      func(ctx context.Context, userID uuid.UUID) ([]*entities.NotificationPreference, error)
	findByUserAndTypeFn func(ctx context.Context, userID uuid.UUID, t entities.NotificationType) ([]*entities.NotificationPreference, error)
	upsertFn            func(ctx context.Context, pref *entities.NotificationPreference) error
}

func (s *stubPreferenceRepo) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entities.NotificationPreference, error) {
	if s.findByUserIDFn != nil {
		return s.findByUserIDFn(ctx, userID)
	}
	return nil, nil
}

func (s *stubPreferenceRepo) FindByUserAndType(ctx context.Context, userID uuid.UUID, t entities.NotificationType) ([]*entities.NotificationPreference, error) {
	if s.findByUserAndTypeFn != nil {
		return s.findByUserAndTypeFn(ctx, userID, t)
	}
	return nil, nil
}

func (s *stubPreferenceRepo) Upsert(ctx context.Context, pref *entities.NotificationPreference) error {
	if s.upsertFn != nil {
		return s.upsertFn(ctx, pref)
	}
	return nil
}

type stubTemplateRenderer struct{}

func (s *stubTemplateRenderer) Render(_ entities.NotificationTemplate) (ports.RenderedContent, error) {
	return ports.RenderedContent{}, nil
}

type stubUnreadCounter struct {
	countFn func(ctx context.Context, userID uuid.UUID) (int64, error)
}

func (s *stubUnreadCounter) CountUnreadByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	if s.countFn != nil {
		return s.countFn(ctx, userID)
	}
	return 0, nil
}

// --- helpers ---

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func withUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return middleware.WithUserID(ctx, userID)
}

type handlerDeps struct {
	notifRepo   *stubNotificationRepo
	prefRepo    *stubPreferenceRepo
	renderer    *stubTemplateRenderer
	unreadCount *stubUnreadCounter
}

func newHandlerWithDeps(deps *handlerDeps) *handlers.NotificationHandler {
	logger := testLogger()

	sendHandler := commands.NewSendNotificationHandler(deps.notifRepo, deps.prefRepo, deps.renderer, logger)
	markReadHandler := commands.NewMarkReadHandler(deps.notifRepo, logger)
	updatePrefsHandler := commands.NewUpdatePreferencesHandler(deps.prefRepo, logger)
	listHandler := queries.NewListNotificationsHandler(deps.notifRepo)
	getPrefsHandler := queries.NewGetPreferencesHandler(deps.prefRepo)
	countHandler := queries.NewCountUnreadHandler(deps.unreadCount)

	return handlers.NewNotificationHandler(
		sendHandler,
		markReadHandler,
		updatePrefsHandler,
		listHandler,
		getPrefsHandler,
		countHandler,
		logger,
	)
}

func defaultDeps() *handlerDeps {
	return &handlerDeps{
		notifRepo:   &stubNotificationRepo{},
		prefRepo:    &stubPreferenceRepo{},
		renderer:    &stubTemplateRenderer{},
		unreadCount: &stubUnreadCounter{},
	}
}

func marshalBody(t *testing.T, v any) *bytes.Reader {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	return bytes.NewReader(b)
}

func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(v); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}

// --- tests ---

func TestSendNotification(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name       string
		body       any
		setupDeps  func(*handlerDeps)
		noAuth     bool
		wantStatus int
		wantErr    string
	}{
		{
			name: "success",
			body: map[string]string{
				"channel": "email",
				"type":    "transactional",
				"subject": "Hello",
				"body":    "World",
			},
			setupDeps:  func(_ *handlerDeps) {},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "invalid JSON",
			body:       nil,
			setupDeps:  func(_ *handlerDeps) {},
			wantStatus: http.StatusBadRequest,
			wantErr:    "invalid request body",
		},
		{
			name: "missing required fields",
			body: map[string]string{
				"channel": "email",
			},
			setupDeps:  func(_ *handlerDeps) {},
			wantStatus: http.StatusBadRequest,
			wantErr:    "channel, type, subject, and body are required",
		},
		{
			name: "channel disabled",
			body: map[string]string{
				"channel": "email",
				"type":    "marketing",
				"subject": "Promo",
				"body":    "Buy now",
			},
			setupDeps: func(d *handlerDeps) {
				d.prefRepo.findByUserAndTypeFn = func(_ context.Context, _ uuid.UUID, _ entities.NotificationType) ([]*entities.NotificationPreference, error) {
					return []*entities.NotificationPreference{
						{Channel: entities.ChannelEmail, Enabled: false},
					}, nil
				}
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantErr:    "channel disabled",
		},
		{
			name: "unauthorized",
			body: map[string]string{
				"channel": "email",
				"type":    "transactional",
				"subject": "Hello",
				"body":    "World",
			},
			noAuth:     true,
			setupDeps:  func(_ *handlerDeps) {},
			wantStatus: http.StatusUnauthorized,
			wantErr:    "unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := defaultDeps()
			tt.setupDeps(deps)
			h := newHandlerWithDeps(deps)

			var req *http.Request
			if tt.body == nil {
				req = httptest.NewRequest(http.MethodPost, "/notifications", bytes.NewReader([]byte("invalid")))
			} else {
				req = httptest.NewRequest(http.MethodPost, "/notifications", marshalBody(t, tt.body))
			}
			req.Header.Set("Content-Type", "application/json")

			if !tt.noAuth {
				req = req.WithContext(withUserID(req.Context(), userID))
			}

			rec := httptest.NewRecorder()
			h.SendNotification(rec, req)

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

			if tt.wantStatus == http.StatusCreated {
				var resp map[string]any
				decodeResponse(t, rec, &resp)
				if resp["id"] == "" {
					t.Error("expected non-empty id")
				}
				if resp["status"] != "pending" {
					t.Errorf("status = %v, want pending", resp["status"])
				}
			}
		})
	}
}

func TestListNotifications(t *testing.T) {
	userID := uuid.New()
	now := time.Now()
	readAt := now.Add(time.Hour)

	tests := []struct {
		name       string
		query      string
		setupDeps  func(*handlerDeps)
		wantStatus int
		wantTotal  int64
		wantLen    int
	}{
		{
			name:  "success with pagination",
			query: "?limit=10&offset=0",
			setupDeps: func(d *handlerDeps) {
				d.notifRepo.findByUserIDFn = func(_ context.Context, _ uuid.UUID, limit, offset int) ([]*entities.Notification, error) {
					if limit != 10 || offset != 0 {
						return nil, fmt.Errorf("unexpected pagination: limit=%d, offset=%d", limit, offset)
					}
					return []*entities.Notification{
						{
							ID:        uuid.New(),
							UserID:    userID,
							Channel:   entities.ChannelEmail,
							Type:      entities.TypeTransactional,
							Status:    entities.StatusDelivered,
							Subject:   "Test",
							Body:      "Body",
							CreatedAt: now,
							ReadAt:    &readAt,
						},
					}, nil
				}
				d.notifRepo.countByUserIDFn = func(_ context.Context, _ uuid.UUID) (int64, error) {
					return 1, nil
				}
			},
			wantStatus: http.StatusOK,
			wantTotal:  1,
			wantLen:    1,
		},
		{
			name:  "default pagination",
			query: "",
			setupDeps: func(d *handlerDeps) {
				d.notifRepo.findByUserIDFn = func(_ context.Context, _ uuid.UUID, _, _ int) ([]*entities.Notification, error) {
					return nil, nil
				}
				d.notifRepo.countByUserIDFn = func(_ context.Context, _ uuid.UUID) (int64, error) {
					return 0, nil
				}
			},
			wantStatus: http.StatusOK,
			wantTotal:  0,
			wantLen:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := defaultDeps()
			tt.setupDeps(deps)
			h := newHandlerWithDeps(deps)

			req := httptest.NewRequest(http.MethodGet, "/notifications"+tt.query, nil)
			req = req.WithContext(withUserID(req.Context(), userID))

			rec := httptest.NewRecorder()
			h.ListNotifications(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			var resp struct {
				Data []json.RawMessage `json:"data"`
				Meta struct {
					Total  int64 `json:"total"`
					Limit  int   `json:"limit"`
					Offset int   `json:"offset"`
				} `json:"meta"`
			}
			decodeResponse(t, rec, &resp)

			if resp.Meta.Total != tt.wantTotal {
				t.Errorf("total = %d, want %d", resp.Meta.Total, tt.wantTotal)
			}
			if len(resp.Data) != tt.wantLen {
				t.Errorf("data len = %d, want %d", len(resp.Data), tt.wantLen)
			}
		})
	}
}

func TestCountUnread(t *testing.T) {
	userID := uuid.New()

	deps := defaultDeps()
	deps.unreadCount.countFn = func(_ context.Context, _ uuid.UUID) (int64, error) {
		return 5, nil
	}
	h := newHandlerWithDeps(deps)

	req := httptest.NewRequest(http.MethodGet, "/notifications/unread/count", nil)
	req = req.WithContext(withUserID(req.Context(), userID))

	rec := httptest.NewRecorder()
	h.CountUnread(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var resp struct {
		Count int64 `json:"count"`
	}
	decodeResponse(t, rec, &resp)

	if resp.Count != 5 {
		t.Errorf("count = %d, want 5", resp.Count)
	}
}

func TestMarkRead(t *testing.T) {
	userID := uuid.New()
	notifID := uuid.New()

	tests := []struct {
		name       string
		id         string
		setupDeps  func(*handlerDeps)
		wantStatus int
		wantErr    string
	}{
		{
			name: "success",
			id:   notifID.String(),
			setupDeps: func(d *handlerDeps) {
				d.notifRepo.findByIDFn = func(_ context.Context, id uuid.UUID) (*entities.Notification, error) {
					return &entities.Notification{
						ID:     id,
						UserID: userID,
						Status: entities.StatusDelivered,
					}, nil
				}
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name: "not found",
			id:   uuid.New().String(),
			setupDeps: func(d *handlerDeps) {
				d.notifRepo.findByIDFn = func(_ context.Context, _ uuid.UUID) (*entities.Notification, error) {
					return nil, domainerrors.NewDomainError("find", domainerrors.ErrNotFound)
				}
			},
			wantStatus: http.StatusNotFound,
			wantErr:    "not found",
		},
		{
			name:       "invalid id",
			id:         "not-a-uuid",
			setupDeps:  func(_ *handlerDeps) {},
			wantStatus: http.StatusBadRequest,
			wantErr:    "invalid notification id",
		},
		{
			name: "forbidden",
			id:   notifID.String(),
			setupDeps: func(d *handlerDeps) {
				d.notifRepo.findByIDFn = func(_ context.Context, id uuid.UUID) (*entities.Notification, error) {
					return &entities.Notification{
						ID:     id,
						UserID: uuid.New(),
						Status: entities.StatusDelivered,
					}, nil
				}
			},
			wantStatus: http.StatusForbidden,
			wantErr:    "forbidden",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := defaultDeps()
			tt.setupDeps(deps)
			h := newHandlerWithDeps(deps)

			req := httptest.NewRequest(http.MethodPatch, "/notifications/"+tt.id+"/read", nil)
			req = req.WithContext(withUserID(req.Context(), userID))

			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.id)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			rec := httptest.NewRecorder()
			h.MarkRead(rec, req)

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

func TestGetPreferences(t *testing.T) {
	userID := uuid.New()

	deps := defaultDeps()
	deps.prefRepo.findByUserIDFn = func(_ context.Context, _ uuid.UUID) ([]*entities.NotificationPreference, error) {
		return []*entities.NotificationPreference{
			{
				ID:      uuid.New(),
				UserID:  userID,
				Type:    entities.TypeTransactional,
				Channel: entities.ChannelEmail,
				Enabled: true,
			},
			{
				ID:      uuid.New(),
				UserID:  userID,
				Type:    entities.TypeMarketing,
				Channel: entities.ChannelPush,
				Enabled: false,
			},
		}, nil
	}
	h := newHandlerWithDeps(deps)

	req := httptest.NewRequest(http.MethodGet, "/notifications/preferences", nil)
	req = req.WithContext(withUserID(req.Context(), userID))

	rec := httptest.NewRecorder()
	h.GetPreferences(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var resp struct {
		Data []struct {
			ID      string `json:"id"`
			Type    string `json:"type"`
			Channel string `json:"channel"`
			Enabled bool   `json:"enabled"`
		} `json:"data"`
	}
	decodeResponse(t, rec, &resp)

	if len(resp.Data) != 2 {
		t.Fatalf("data len = %d, want 2", len(resp.Data))
	}

	if resp.Data[0].Type != "transactional" {
		t.Errorf("data[0].type = %q, want transactional", resp.Data[0].Type)
	}
	if resp.Data[1].Enabled != false {
		t.Error("data[1].enabled = true, want false")
	}
}

func TestUpdatePreferences(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name       string
		body       any
		setupDeps  func(*handlerDeps)
		wantStatus int
		wantErr    string
	}{
		{
			name: "success",
			body: map[string]any{
				"type":    "transactional",
				"channel": "email",
				"enabled": true,
			},
			setupDeps:  func(_ *handlerDeps) {},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "invalid JSON",
			body:       nil,
			setupDeps:  func(_ *handlerDeps) {},
			wantStatus: http.StatusBadRequest,
			wantErr:    "invalid request body",
		},
		{
			name: "missing required fields",
			body: map[string]any{
				"enabled": true,
			},
			setupDeps:  func(_ *handlerDeps) {},
			wantStatus: http.StatusBadRequest,
			wantErr:    "type and channel are required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := defaultDeps()
			tt.setupDeps(deps)
			h := newHandlerWithDeps(deps)

			var req *http.Request
			if tt.body == nil {
				req = httptest.NewRequest(http.MethodPut, "/notifications/preferences", bytes.NewReader([]byte("invalid")))
			} else {
				req = httptest.NewRequest(http.MethodPut, "/notifications/preferences", marshalBody(t, tt.body))
			}
			req.Header.Set("Content-Type", "application/json")
			req = req.WithContext(withUserID(req.Context(), userID))

			rec := httptest.NewRecorder()
			h.UpdatePreferences(rec, req)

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

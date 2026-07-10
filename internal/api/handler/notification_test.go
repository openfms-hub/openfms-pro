package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestNotificationHandlerListAndUnreadCountUseResolvedScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	notificationID := uuid.New()
	alertID := uuid.New()
	notifications := &fakeNotificationRepository{
		records: []*repository.NotificationRecord{{
			ID:        notificationID,
			TenantID:  tenantID,
			AlertID:   &alertID,
			Channel:   repository.NotificationChannelWeb,
			Status:    repository.NotificationStatusPending,
			Title:     "Overspeed",
			Body:      "Speed alert",
			Payload:   map[string]any{"web_sound": true},
			CreatedAt: time.Now().UTC(),
		}},
		unreadCount: 1,
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	listRec := serveNotificationRequest(t, notifications, scope, tenantID, accountID, http.MethodGet, "/api/notifications")
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected list 200, got %d: %s", listRec.Code, listRec.Body.String())
	}
	var listBody map[string]any
	if err := json.Unmarshal(listRec.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("unmarshal list response: %v", err)
	}
	if len(listBody["data"].([]any)) != 1 {
		t.Fatalf("expected one notification, got %#v", listBody)
	}
	if notifications.gotListScope == nil {
		t.Fatalf("expected list to receive resolved scope")
	}

	countRec := serveNotificationRequest(t, notifications, scope, tenantID, accountID, http.MethodGet, "/api/notifications/unread-count")
	if countRec.Code != http.StatusOK {
		t.Fatalf("expected count 200, got %d: %s", countRec.Code, countRec.Body.String())
	}
	var countBody map[string]any
	if err := json.Unmarshal(countRec.Body.Bytes(), &countBody); err != nil {
		t.Fatalf("unmarshal count response: %v", err)
	}
	data := countBody["data"].(map[string]any)
	if data["unread_count"].(float64) != 1 {
		t.Fatalf("expected unread count 1, got %#v", countBody)
	}
}

func TestNotificationHandlerMarkRead(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	notificationID := uuid.New()
	notifications := &fakeNotificationRepository{
		readRecord: &repository.NotificationRecord{
			ID:        notificationID,
			TenantID:  tenantID,
			Channel:   repository.NotificationChannelWeb,
			Status:    repository.NotificationStatusRead,
			Title:     "Overspeed",
			CreatedAt: time.Now().UTC(),
			ReadAt:    timePtr(time.Now().UTC()),
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveNotificationRequest(t, notifications, scope, tenantID, accountID, http.MethodPatch, "/api/notifications/"+notificationID.String()+"/read")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected mark read 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if notifications.markReadID != notificationID {
		t.Fatalf("expected mark read id %s, got %s", notificationID, notifications.markReadID)
	}
}

func TestNotificationHandlerMarkAllRead(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	notifications := &fakeNotificationRepository{markAllCount: 3}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveNotificationRequest(t, notifications, scope, tenantID, accountID, http.MethodPatch, "/api/notifications/read-all")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected mark all 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !notifications.markAllCalled {
		t.Fatal("expected mark all repository call")
	}
}

func serveNotificationRequest(t *testing.T, notifications repository.NotificationRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "notification-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewNotificationHandler(&repository.Repositories{Notifications: notifications, Orgs: &fakeOrganizationScopeRepository{scope: scope}}, nil)
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/notifications", h.List)
	router.Get("/api/notifications/unread-count", h.UnreadCount)
	router.Patch("/api/notifications/{id}/read", h.MarkRead)
	router.Patch("/api/notifications/read-all", h.MarkAllRead)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeNotificationRepository struct {
	records       []*repository.NotificationRecord
	readRecord    *repository.NotificationRecord
	unreadCount   int
	markAllCount  int
	markReadID    uuid.UUID
	markAllCalled bool
	gotListScope  *repository.AccountScope
}

func (r *fakeNotificationRepository) Create(context.Context, *repository.NotificationRecord) error {
	return nil
}

func (r *fakeNotificationRepository) ListVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *repository.AccountScope, filter repository.NotificationListFilter) ([]*repository.NotificationRecord, error) {
	r.gotListScope = scope
	return r.records, nil
}

func (r *fakeNotificationRepository) UnreadCountVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *repository.AccountScope) (int, error) {
	return r.unreadCount, nil
}

func (r *fakeNotificationRepository) MarkReadVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *repository.AccountScope, id uuid.UUID) (*repository.NotificationRecord, error) {
	r.markReadID = id
	return r.readRecord, nil
}

func (r *fakeNotificationRepository) MarkAllReadVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *repository.AccountScope) (int, error) {
	r.markAllCalled = true
	return r.markAllCount, nil
}

func timePtr(value time.Time) *time.Time {
	return &value
}

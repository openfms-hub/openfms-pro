package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	mediaservice "github.com/openfms-hub/open-fms/internal/service/media"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestMediaHandlerGetReturnsSafeMetadata(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	mediaID := uuid.New()
	channelID := uuid.New()
	repo := &fakeMediaRepository{media: &repository.MediaObject{
		ID:         mediaID,
		TenantID:   tenantID,
		MediaType:  "clip",
		StorageURI: "s3://private/evidence.mp4",
		Metadata: map[string]any{
			"codec":       "h264",
			"resolution":  "1080p",
			"preview_uri": "demo://adas-forward-collision-preview.jpg",
			"secret":      "must-not-leak",
		},
		Preview: repository.MediaPreviewDescriptor{
			Status:     repository.MediaPreviewAvailable,
			Kind:       repository.MediaPreviewKindImage,
			StorageRef: "demo://adas-forward-collision-preview.jpg",
		},
		Channel: &repository.MediaChannel{
			ID:          channelID,
			TenantID:    tenantID,
			DeviceID:    uuid.New(),
			ChannelNo:   "CH1",
			Name:        "Front Camera",
			ChannelType: "front_camera",
			Status:      "active",
		},
	}}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}
	recorder := serveMediaRequest(t, repo, &fakePreviewResolver{}, scope, tenantID, accountID, "/api/media/"+mediaID.String())

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal metadata response: %v", err)
	}
	data := body["data"].(map[string]any)
	if data["id"] != mediaID.String() || data["media_type"] != "clip" {
		t.Fatalf("unexpected media payload: %#v", data)
	}
	if _, leaked := data["storage_uri"]; leaked {
		t.Fatalf("storage_uri must not be exposed: %#v", data)
	}
	metadata := data["metadata"].(map[string]any)
	if metadata["codec"] != "h264" || metadata["resolution"] != "1080p" {
		t.Fatalf("unexpected metadata: %#v", metadata)
	}
	if _, leaked := metadata["preview_uri"]; leaked {
		t.Fatalf("preview_uri must not be exposed: %#v", metadata)
	}
	if _, leaked := metadata["secret"]; leaked {
		t.Fatalf("secret metadata must not be exposed: %#v", metadata)
	}
	if repo.gotScope != scope {
		t.Fatalf("expected resolved account scope, got %#v", repo.gotScope)
	}
}

func TestMediaHandlerPreviewReturnsPrivateJPEG(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	mediaID := uuid.New()
	repo := &fakeMediaRepository{media: &repository.MediaObject{ID: mediaID, TenantID: tenantID}}
	preview := &fakePreviewResolver{content: &mediaservice.PreviewContent{
		Data:        []byte{0xff, 0xd8, 0xff, 0xd9},
		ContentType: "image/jpeg",
		Filename:    "evidence.jpg",
	}}
	recorder := serveMediaRequest(t, repo, preview, &repository.AccountScope{
		TenantID:       tenantID,
		HasTenantScope: true,
	}, tenantID, accountID, "/api/media/"+mediaID.String()+"/preview")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if recorder.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("unexpected content type: %s", recorder.Header().Get("Content-Type"))
	}
	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected nosniff header, got %q", recorder.Header().Get("X-Content-Type-Options"))
	}
	if !strings.Contains(recorder.Header().Get("Cache-Control"), "private") {
		t.Fatalf("expected private cache control, got %q", recorder.Header().Get("Cache-Control"))
	}
	if recorder.Body.Len() != 4 || preview.gotMedia == nil || preview.gotMedia.ID != mediaID {
		t.Fatalf("unexpected preview response body=% x media=%#v", recorder.Body.Bytes(), preview.gotMedia)
	}
}

func TestMediaHandlerPreviewErrorsAreStable(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	mediaID := uuid.New()
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}
	tests := []struct {
		name       string
		repoErr    error
		previewErr error
		wantStatus int
		wantCode   string
	}{
		{name: "not found", repoErr: repository.ErrNotFound, wantStatus: http.StatusNotFound, wantCode: "common.not_found"},
		{name: "unavailable", previewErr: mediaservice.ErrPreviewUnavailable, wantStatus: http.StatusNotFound, wantCode: "media.preview_unavailable"},
		{name: "unsupported", previewErr: mediaservice.ErrPreviewUnsupported, wantStatus: http.StatusUnsupportedMediaType, wantCode: "media.preview_unsupported"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeMediaRepository{
				media: &repository.MediaObject{ID: mediaID, TenantID: tenantID},
				err:   tt.repoErr,
			}
			preview := &fakePreviewResolver{err: tt.previewErr}
			recorder := serveMediaRequest(t, repo, preview, scope, tenantID, accountID, "/api/media/"+mediaID.String()+"/preview")
			if recorder.Code != tt.wantStatus {
				t.Fatalf("expected %d, got %d: %s", tt.wantStatus, recorder.Code, recorder.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal error response: %v", err)
			}
			errorBody := body["error"].(map[string]any)
			if errorBody["code"] != tt.wantCode {
				t.Fatalf("expected error code %q, got %#v", tt.wantCode, errorBody)
			}
		})
	}
}

func TestMediaHandlerNoBusinessScopeDoesNotExposeMedia(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	mediaID := uuid.New()
	repo := &fakeMediaRepository{err: repository.ErrNotFound}
	recorder := serveMediaRequest(t, repo, &fakePreviewResolver{}, &repository.AccountScope{
		TenantID: tenantID,
	}, tenantID, accountID, "/api/media/"+mediaID.String())

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for no business scope, got %d: %s", recorder.Code, recorder.Body.String())
	}
}

func TestMediaHandlerRejectsInvalidID(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	recorder := serveMediaRequest(t, &fakeMediaRepository{}, &fakePreviewResolver{}, &repository.AccountScope{
		TenantID:       tenantID,
		HasTenantScope: true,
	}, tenantID, accountID, "/api/media/not-a-uuid")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
	}
}

func serveMediaRequest(t *testing.T, mediaRepo repository.MediaRepository, preview mediaservice.PreviewResolver, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, path string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "media-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	handler := NewMediaHandler(&repository.Repositories{
		Media: mediaRepo,
		Orgs:  &fakeOrganizationScopeRepository{scope: scope},
	}, nil, preview)
	router := chi.NewRouter()
	router.Get("/api/media/{id}", handler.Get)
	router.Get("/api/media/{id}/preview", handler.Preview)
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("X-Request-ID", "media-test-request-id")
	recorder := httptest.NewRecorder()
	apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router)).ServeHTTP(recorder, request)
	return recorder
}

type fakeMediaRepository struct {
	media              *repository.MediaObject
	err                error
	gotID              uuid.UUID
	gotScope           *repository.AccountScope
	channels           []*repository.MediaChannel
	channelsErr        error
	gotChannelTenantID uuid.UUID
	gotChannelDeviceID uuid.UUID
}

func (r *fakeMediaRepository) GetByIDScoped(ctx context.Context, id uuid.UUID, scope *repository.AccountScope) (*repository.MediaObject, error) {
	r.gotID = id
	r.gotScope = scope
	if r.err != nil {
		return nil, r.err
	}
	if r.media == nil {
		return nil, repository.ErrNotFound
	}
	return r.media, nil
}

func (r *fakeMediaRepository) ListByAlertScoped(ctx context.Context, alertID uuid.UUID, scope *repository.AccountScope, limit int) ([]*repository.MediaObject, error) {
	return nil, errors.New("not implemented")
}

func (r *fakeMediaRepository) ListChannelsByDevice(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID) ([]*repository.MediaChannel, error) {
	r.gotChannelTenantID = tenantID
	r.gotChannelDeviceID = deviceID
	if r.channelsErr != nil {
		return nil, r.channelsErr
	}
	return r.channels, nil
}

func (r *fakeMediaRepository) CreateChannel(ctx context.Context, channel *repository.MediaChannel) error {
	if channel.ID == uuid.Nil {
		channel.ID = uuid.New()
	}
	if channel.Status == "" {
		channel.Status = "active"
	}
	r.channels = append(r.channels, channel)
	return nil
}

type fakePreviewResolver struct {
	content  *mediaservice.PreviewContent
	err      error
	gotMedia *repository.MediaObject
}

func (r *fakePreviewResolver) Resolve(ctx context.Context, media *repository.MediaObject) (*mediaservice.PreviewContent, error) {
	r.gotMedia = media
	if r.err != nil {
		return nil, r.err
	}
	if r.content == nil {
		return &mediaservice.PreviewContent{Data: []byte{}, ContentType: "image/jpeg", Filename: "empty.jpg"}, nil
	}
	return r.content, nil
}

var _ repository.MediaRepository = (*fakeMediaRepository)(nil)
var _ mediaservice.PreviewResolver = (*fakePreviewResolver)(nil)

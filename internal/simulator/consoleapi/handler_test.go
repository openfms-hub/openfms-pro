package consoleapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	simruntime "github.com/openfms-hub/open-fms/internal/simulator/runtime"
)

func TestHealthAndDeviceGeneration(t *testing.T) {
	manager := simruntime.NewManager()
	defer manager.Shutdown()
	handler := New(manager, nil)

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/health", nil))
	if health.Code != http.StatusOK || !strings.Contains(health.Body.String(), `"status":"ok"`) {
		t.Fatalf("health response: %d %s", health.Code, health.Body.String())
	}

	body := `{"gateway_host":"gateway","gateway_port":7611,"protocol":"jtt808","count":2,"identity_start":"13800001002","report_interval_seconds":5,"scenario":"shanghai-loop"}`
	generated := httptest.NewRecorder()
	handler.ServeHTTP(generated, httptest.NewRequest(http.MethodPost, "/api/devices/generate", strings.NewReader(body)))
	if generated.Code != http.StatusCreated || !strings.Contains(generated.Body.String(), `"identity":"13800001003"`) {
		t.Fatalf("generate response: %d %s", generated.Code, generated.Body.String())
	}

	listed := httptest.NewRecorder()
	handler.ServeHTTP(listed, httptest.NewRequest(http.MethodGet, "/api/devices", nil))
	if listed.Code != http.StatusOK || !strings.Contains(listed.Body.String(), `"sim-002"`) {
		t.Fatalf("list response: %d %s", listed.Code, listed.Body.String())
	}
}

func TestGenerateRejectsUnknownJSONField(t *testing.T) {
	manager := simruntime.NewManager()
	defer manager.Shutdown()
	handler := New(manager, nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/devices/generate", strings.NewReader(`{"unexpected":true}`)))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

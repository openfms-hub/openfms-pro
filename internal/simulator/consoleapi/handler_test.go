package consoleapi

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	simruntime "github.com/openfms-hub/open-fms/internal/simulator/runtime"
)

func TestBuildInfoAndStaticNoStore(t *testing.T) {
	manager := simruntime.NewManager()
	defer manager.Shutdown()
	static := fstest.MapFS{"index.html": {Data: []byte("<html>ok</html>")}}
	handler := NewWithBuildInfo(manager, static, BuildInfo{Version: "v1.80", Commit: "abcdef123456", Time: "2026-07-26T08:00:00Z"})

	build := httptest.NewRecorder()
	handler.ServeHTTP(build, httptest.NewRequest(http.MethodGet, "/api/build-info", nil))
	if build.Code != http.StatusOK || !strings.Contains(build.Body.String(), `"commit":"abcdef123456"`) || !strings.Contains(build.Body.String(), `"time":"2026-07-26T08:00:00Z"`) {
		t.Fatalf("build info response: %d %s", build.Code, build.Body.String())
	}

	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusOK || page.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("static response: status=%d cache=%q body=%s", page.Code, page.Header().Get("Cache-Control"), page.Body.String())
	}
}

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

	scenarios := httptest.NewRecorder()
	handler.ServeHTTP(scenarios, httptest.NewRequest(http.MethodGet, "/api/scenarios", nil))
	if scenarios.Code != http.StatusOK || !strings.Contains(scenarios.Body.String(), `"id":"normal"`) || !strings.Contains(scenarios.Body.String(), `"id":"weak-network"`) {
		t.Fatalf("scenarios response: %d %s", scenarios.Code, scenarios.Body.String())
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

func TestDeviceSettingsAndCSVRouteUpload(t *testing.T) {
	manager := simruntime.NewManager()
	defer manager.Shutdown()
	handler := New(manager, nil)

	body := `{"gateway_host":"gateway","gateway_port":7611,"protocol":"jtt808","count":1,"identity_start":"13800001002"}`
	generated := httptest.NewRecorder()
	handler.ServeHTTP(generated, httptest.NewRequest(http.MethodPost, "/api/devices/generate", strings.NewReader(body)))
	if generated.Code != http.StatusCreated {
		t.Fatalf("generate response: %d %s", generated.Code, generated.Body.String())
	}

	settings := `{"scenario":"stationary","report_interval_seconds":12,"ignition":false,"registration":{"protocol_version":"JT/T 808-2019","province_id":31,"city_id":1,"manufacturer_id":"OPENFMS","terminal_model":"OPENFMS-MDVR-SIM","terminal_id":"T13800001002","plate_color":2,"vehicle_identifier":"SH12345"}}`
	updated := httptest.NewRecorder()
	handler.ServeHTTP(updated, httptest.NewRequest(http.MethodPost, "/api/devices/sim-001/settings", strings.NewReader(settings)))
	if updated.Code != http.StatusOK || !strings.Contains(updated.Body.String(), `"scenario":"stationary"`) || !strings.Contains(updated.Body.String(), `"vehicle_identifier":"SH12345"`) {
		t.Fatalf("settings response: %d %s", updated.Code, updated.Body.String())
	}
	params := `{"terminal_parameters":{"interval_seconds":15,"heartbeat_interval":25,"tcp_timeout":45,"server_ip":"gw.local","server_port":7612,"apn":"cmnet"}}`
	paramUpdate := httptest.NewRecorder()
	handler.ServeHTTP(paramUpdate, httptest.NewRequest(http.MethodPost, "/api/devices/sim-001/settings", strings.NewReader(params)))
	if paramUpdate.Code != http.StatusOK || !strings.Contains(paramUpdate.Body.String(), `"server_ip":"gw.local"`) || !strings.Contains(paramUpdate.Body.String(), `"interval_seconds":15`) {
		t.Fatalf("terminal parameters response: %d %s", paramUpdate.Code, paramUpdate.Body.String())
	}
	fault := httptest.NewRecorder()
	handler.ServeHTTP(fault, httptest.NewRequest(http.MethodPost, "/api/devices/sim-001/faults", strings.NewReader(`{"fault":"bad_auth"}`)))
	if fault.Code != http.StatusOK || !strings.Contains(fault.Body.String(), `"bad_auth":true`) {
		t.Fatalf("fault response: %d %s", fault.Code, fault.Body.String())
	}

	var upload bytes.Buffer
	writer := multipart.NewWriter(&upload)
	file, err := writer.CreateFormFile("file", "production-route.csv")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = file.Write([]byte("timestamp,latitude,longitude,speed\n2026-07-23T10:00:00Z,31.1,121.1,10\n2026-07-23T10:00:05Z,31.2,121.2,20\n"))
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	uploaded := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/devices/sim-001/route-csv", &upload)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	handler.ServeHTTP(uploaded, request)
	if uploaded.Code != http.StatusOK || !strings.Contains(uploaded.Body.String(), `"route_source":"csv"`) || !strings.Contains(uploaded.Body.String(), `"point_count":2`) {
		t.Fatalf("upload response: %d %s", uploaded.Code, uploaded.Body.String())
	}
}

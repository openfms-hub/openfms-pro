package runtime

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
	"github.com/openfms-hub/open-fms/internal/simulator/jtt808client"
)

type fakeSession struct {
	mu        sync.Mutex
	done      chan struct{}
	closeOnce sync.Once
	points    []simulatorconfig.Point
	interval  time.Duration
	params    map[string]any
	heartbeat bool
}

func newFakeSession(interval time.Duration) *fakeSession {
	seconds := int(interval.Seconds())
	if seconds < 1 {
		seconds = 1
	}
	return &fakeSession{done: make(chan struct{}), interval: interval, heartbeat: true, params: map[string]any{
		"heartbeat_interval": 20,
		"tcp_timeout":        60,
		"server_ip":          "gateway",
		"server_port":        7611,
		"apn":                "openfms",
		"interval_seconds":   seconds,
	}}
}
func (s *fakeSession) Done() <-chan struct{} { return s.done }
func (s *fakeSession) Close() error          { s.closeOnce.Do(func() { close(s.done) }); return nil }
func (s *fakeSession) ReportInterval() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.interval
}
func (s *fakeSession) SetReportInterval(interval time.Duration) {
	s.mu.Lock()
	s.interval = interval
	s.params["interval_seconds"] = int(interval.Seconds())
	s.mu.Unlock()
}
func (s *fakeSession) TerminalParameters() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make(map[string]any, len(s.params))
	for key, value := range s.params {
		result[key] = value
	}
	return result
}
func (s *fakeSession) SetTerminalParameters(params map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, value := range params {
		s.params[key] = value
	}
	if seconds, ok := params["interval_seconds"].(int); ok {
		s.interval = time.Duration(seconds) * time.Second
	}
}
func (s *fakeSession) SetHeartbeatEnabled(enabled bool) {
	s.mu.Lock()
	s.heartbeat = enabled
	s.mu.Unlock()
}
func (s *fakeSession) SendLocation(ctx context.Context, point simulatorconfig.Point) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	s.points = append(s.points, point)
	s.mu.Unlock()
	return nil
}
func (s *fakeSession) pointCount() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.points) }
func (s *fakeSession) lastPoint() simulatorconfig.Point {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.points[len(s.points)-1]
}
func (s *fakeSession) heartbeatEnabled() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.heartbeat }

func validGenerateRequest() GenerateRequest {
	return GenerateRequest{GatewayHost: "gateway", GatewayPort: 7611, Protocol: "jtt808", Count: 2, IdentityStart: "13800001002", ReportIntervalSeconds: 1, Scenario: "normal"}
}

func TestManagerDeviceLifecycleAndReporting(t *testing.T) {
	var sessions []*fakeSession
	manager := NewManager(WithDialer(func(_ context.Context, opts jtt808client.Options) (wireSession, error) {
		session := newFakeSession(10 * time.Millisecond)
		sessions = append(sessions, session)
		return session, nil
	}))
	defer manager.Shutdown()
	devices, err := manager.Generate(validGenerateRequest())
	if err != nil || len(devices) != 2 || devices[1].Identity != "13800001003" {
		t.Fatalf("unexpected generated devices: %+v, err=%v", devices, err)
	}
	if devices[0].TerminalParameters["server_ip"] != "gateway" || devices[0].TerminalParameters["interval_seconds"] != 1 {
		t.Fatalf("default terminal parameters were not exposed: %+v", devices[0].TerminalParameters)
	}
	device, err := manager.Connect(devices[0].ID)
	if err != nil || device.ConnectionStatus != "online" {
		t.Fatalf("connect: %+v, err=%v", device, err)
	}
	if device.TerminalParameters["interval_seconds"] != 1 {
		t.Fatalf("connected terminal parameters were not synced from session: %+v", device.TerminalParameters)
	}
	if _, err := manager.StartReporting(device.ID); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for sessions[0].pointCount() < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if sessions[0].pointCount() < 2 {
		t.Fatal("periodic reports were not sent")
	}
	stopped, err := manager.StopReporting(device.ID)
	if err != nil || stopped.ReportingStatus != "stopped" {
		t.Fatalf("stop: %+v, err=%v", stopped, err)
	}
	disconnected, err := manager.Disconnect(device.ID)
	if err != nil || disconnected.ConnectionStatus != "disconnected" {
		t.Fatalf("disconnect: %+v, err=%v", disconnected, err)
	}
}

func TestManagerTriggerAlertUsesWireLocation(t *testing.T) {
	session := newFakeSession(time.Second)
	manager := NewManager(WithDialer(func(context.Context, jtt808client.Options) (wireSession, error) { return session, nil }))
	defer manager.Shutdown()
	devices, _ := manager.Generate(validGenerateRequest())
	_, _ = manager.Connect(devices[0].ID)
	if _, err := manager.TriggerAlert(devices[0].ID, "sos"); err != nil {
		t.Fatal(err)
	}
	point := session.lastPoint()
	if len(point.Alarms) != 1 || point.Alarms[0] != "sos" {
		t.Fatalf("unexpected alert point: %+v", point)
	}
	if _, err := manager.TriggerAlert(devices[0].ID, "unsupported"); err == nil {
		t.Fatal("expected unsupported alert error")
	}
}

func TestManagerScenarioTemplatesExposeExpectedSemantics(t *testing.T) {
	manager := NewManager()
	defer manager.Shutdown()
	scenarios := manager.Scenarios()
	if len(scenarios) != 7 {
		t.Fatalf("scenario count=%d, want 7: %+v", len(scenarios), scenarios)
	}

	parkedReq := validGenerateRequest()
	parkedReq.Count = 1
	parkedReq.Scenario = "parked"
	parked, err := manager.Generate(parkedReq)
	if err != nil {
		t.Fatal(err)
	}
	if parked[0].Ignition || parked[0].Speed != 0 {
		t.Fatalf("parked scenario mismatch: %+v", parked[0])
	}
	if parked[0].MediaCapability.Protocol != "JT/T 1078" || parked[0].MediaCapability.ChannelCount != 4 {
		t.Fatalf("media capability mismatch: %+v", parked[0].MediaCapability)
	}

	sosReq := validGenerateRequest()
	sosReq.Count = 1
	sosReq.Scenario = "sos"
	session := newFakeSession(time.Second)
	manager = NewManager(WithDialer(func(context.Context, jtt808client.Options) (wireSession, error) { return session, nil }))
	defer manager.Shutdown()
	devices, _ := manager.Generate(sosReq)
	_, _ = manager.Connect(devices[0].ID)
	if _, err := manager.SendLocation(devices[0].ID); err != nil {
		t.Fatal(err)
	}
	point := session.lastPoint()
	if len(point.Alarms) != 1 || point.Alarms[0] != "sos" {
		t.Fatalf("sos scenario did not attach alarm: %+v", point)
	}
}

func TestManagerFaultInjection(t *testing.T) {
	session := newFakeSession(time.Second)
	manager := NewManager(WithDialer(func(context.Context, jtt808client.Options) (wireSession, error) { return session, nil }))
	defer manager.Shutdown()
	devices, _ := manager.Generate(validGenerateRequest())
	_, _ = manager.Connect(devices[0].ID)

	view, err := manager.InjectFault(devices[0].ID, FaultRequest{Fault: "stop_heartbeat"})
	if err != nil {
		t.Fatal(err)
	}
	if !view.Faults["stop_heartbeat"] || session.heartbeatEnabled() {
		t.Fatalf("heartbeat fault was not applied: view=%+v heartbeat=%v", view.Faults, session.heartbeatEnabled())
	}
	if _, err := manager.InjectFault(devices[0].ID, FaultRequest{Fault: "abnormal_location"}); err != nil {
		t.Fatal(err)
	}
	point := session.lastPoint()
	if point.Latitude != 0 || point.Longitude != 0 || point.Speed != 999 {
		t.Fatalf("abnormal location was not sent: %+v", point)
	}
	view, err = manager.InjectFault(devices[0].ID, FaultRequest{Fault: "stop_positioning"})
	if err != nil {
		t.Fatal(err)
	}
	if view.ReportingStatus != "stopped" || !view.Faults["stop_positioning"] {
		t.Fatalf("positioning fault was not applied: %+v", view)
	}
	if _, err := manager.InjectFault(devices[0].ID, FaultRequest{Fault: "bad_auth"}); err == nil {
		t.Fatal("expected bad_auth conflict while online")
	}
}

func TestManagerRejectsRegenerationWhileConnected(t *testing.T) {
	manager := NewManager(WithDialer(func(context.Context, jtt808client.Options) (wireSession, error) {
		return newFakeSession(time.Second), nil
	}))
	defer manager.Shutdown()
	devices, _ := manager.Generate(validGenerateRequest())
	_, _ = manager.Connect(devices[0].ID)
	if _, err := manager.Generate(validGenerateRequest()); err == nil {
		t.Fatal("expected regeneration conflict")
	}
}

func TestManagerReconnectsWithBoundedBackoffAndResumesReporting(t *testing.T) {
	var mu sync.Mutex
	var sessions []*fakeSession
	manager := NewManager(
		WithReconnectBackoffs([]time.Duration{0}),
		WithDialer(func(context.Context, jtt808client.Options) (wireSession, error) {
			mu.Lock()
			defer mu.Unlock()
			session := newFakeSession(time.Hour)
			sessions = append(sessions, session)
			return session, nil
		}),
	)
	defer manager.Shutdown()
	devices, _ := manager.Generate(validGenerateRequest())
	if _, err := manager.Connect(devices[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.StartReporting(devices[0].ID); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	first := sessions[0]
	mu.Unlock()
	_ = first.Close()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		count := len(sessions)
		mu.Unlock()
		view, _ := manager.Device(devices[0].ID)
		if count == 2 && view.ConnectionStatus == "online" && view.ReportingStatus == "reporting" {
			return
		}
		time.Sleep(time.Millisecond)
	}
	view, _ := manager.Device(devices[0].ID)
	mu.Lock()
	count := len(sessions)
	mu.Unlock()
	t.Fatalf("reconnect did not recover: sessions=%d view=%+v", count, view)
}

func TestManagerExplicitDisconnectDoesNotReconnect(t *testing.T) {
	var mu sync.Mutex
	dials := 0
	manager := NewManager(
		WithReconnectBackoffs([]time.Duration{0, 0}),
		WithDialer(func(context.Context, jtt808client.Options) (wireSession, error) {
			mu.Lock()
			dials++
			mu.Unlock()
			return newFakeSession(time.Second), nil
		}),
	)
	defer manager.Shutdown()
	devices, _ := manager.Generate(validGenerateRequest())
	_, _ = manager.Connect(devices[0].ID)
	if _, err := manager.Disconnect(devices[0].ID); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if dials != 1 {
		t.Fatalf("dial count = %d, want 1 after explicit disconnect", dials)
	}
}

func TestManagerBadAuthFailureDoesNotStartReconnectLoop(t *testing.T) {
	var mu sync.Mutex
	dials := 0
	manager := NewManager(
		WithReconnectBackoffs([]time.Duration{0, 0, 0}),
		WithDialer(func(_ context.Context, opts jtt808client.Options) (wireSession, error) {
			mu.Lock()
			dials++
			mu.Unlock()
			if opts.AuthToken != "invalid-token" {
				t.Fatalf("AuthToken = %q, want transient bad auth", opts.AuthToken)
			}
			return nil, errors.New("authentication rejected")
		}),
	)
	defer manager.Shutdown()
	devices, _ := manager.Generate(validGenerateRequest())
	if _, err := manager.InjectFault(devices[0].ID, FaultRequest{Fault: "bad_auth"}); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Connect(devices[0].ID); err == nil {
		t.Fatal("expected bad authentication failure")
	}
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if dials != 1 {
		t.Fatalf("dial count = %d, want exactly one bad-auth attempt", dials)
	}
}

func TestManagerReconnectStopsAfterConfiguredAttempts(t *testing.T) {
	var mu sync.Mutex
	dials := 0
	first := newFakeSession(time.Second)
	manager := NewManager(
		WithReconnectBackoffs([]time.Duration{0, 0, 0}),
		WithDialer(func(context.Context, jtt808client.Options) (wireSession, error) {
			mu.Lock()
			defer mu.Unlock()
			dials++
			if dials == 1 {
				return first, nil
			}
			return nil, errors.New("gateway unavailable")
		}),
	)
	defer manager.Shutdown()
	devices, _ := manager.Generate(validGenerateRequest())
	_, _ = manager.Connect(devices[0].ID)
	_ = first.Close()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		view, _ := manager.Device(devices[0].ID)
		if view.ConnectionStatus == "error" {
			mu.Lock()
			count := dials
			mu.Unlock()
			if count != 4 {
				t.Fatalf("dial count = %d, want initial + 3 retries", count)
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	view, _ := manager.Device(devices[0].ID)
	t.Fatalf("reconnect attempts did not terminate: %+v", view)
}

func TestManagerAppliesDeviceSettings(t *testing.T) {
	session := newFakeSession(time.Second)
	manager := NewManager(WithDialer(func(context.Context, jtt808client.Options) (wireSession, error) { return session, nil }))
	defer manager.Shutdown()
	devices, _ := manager.Generate(validGenerateRequest())
	view, err := manager.ApplySettings(devices[0].ID, DeviceSettingsRequest{
		ReportIntervalSeconds: 15,
		Ignition:              boolPtr(false),
		Registration: RegistrationProfile{
			ProtocolVersion:   "JT/T 808-2019",
			ProvinceID:        31,
			CityID:            1,
			ManufacturerID:    "OPENFMS",
			TerminalModel:     "OPENFMS-MDVR-SIM",
			TerminalID:        "T13800001002",
			PlateColor:        2,
			VehicleIdentifier: "SH12345",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if view.ReportIntervalSeconds != 15 || view.Ignition {
		t.Fatalf("settings were not applied: %+v", view)
	}
	if view.Registration.VehicleIdentifier != "SH12345" {
		t.Fatalf("registration was not applied: %+v", view.Registration)
	}
	_, _ = manager.Connect(devices[0].ID)
	if _, err := manager.ApplySettings(devices[0].ID, DeviceSettingsRequest{Registration: RegistrationProfile{VehicleIdentifier: "SH67890"}}); err == nil {
		t.Fatal("expected connected registration change conflict")
	}
	updated, err := manager.ApplySettings(devices[0].ID, DeviceSettingsRequest{ReportIntervalSeconds: 3})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ReportIntervalSeconds != 3 || session.ReportInterval() != 3*time.Second {
		t.Fatalf("interval was not updated online: view=%+v session=%v", updated, session.ReportInterval())
	}
	updated, err = manager.ApplySettings(devices[0].ID, DeviceSettingsRequest{TerminalParameters: map[string]any{
		"heartbeat_interval": 25,
		"tcp_timeout":        45,
		"server_ip":          "gw.local",
		"server_port":        7612,
		"apn":                "cmnet",
		"interval_seconds":   8,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ReportIntervalSeconds != 8 || session.ReportInterval() != 8*time.Second {
		t.Fatalf("terminal interval parameter was not applied: view=%+v session=%v", updated, session.ReportInterval())
	}
	if updated.TerminalParameters["server_ip"] != "gw.local" || updated.TerminalParameters["apn"] != "cmnet" {
		t.Fatalf("terminal parameters were not applied: %+v", updated.TerminalParameters)
	}
	if _, err := manager.ApplySettings(devices[0].ID, DeviceSettingsRequest{TerminalParameters: map[string]any{"unsupported": 1}}); err == nil {
		t.Fatal("expected unsupported terminal parameter error")
	}
}

func TestManagerAppliesCSVRoute(t *testing.T) {
	session := newFakeSession(time.Second)
	manager := NewManager(WithDialer(func(context.Context, jtt808client.Options) (wireSession, error) { return session, nil }))
	defer manager.Shutdown()
	devices, _ := manager.Generate(validGenerateRequest())
	csv := strings.NewReader("timestamp,latitude,longitude,speed,heading,altitude,ignition\n2026-07-23T10:00:00Z,31.1,121.1,10,90,8,true\nbad,row\n2026-07-23T10:00:05Z,31.2,121.2,20,91,9,false\n")
	view, summary, err := manager.ApplyRouteCSV(devices[0].ID, "production-route.csv", csv)
	if err != nil {
		t.Fatal(err)
	}
	if view.RouteSource != "csv" || view.RouteSummary.PointCount != 2 || summary.InvalidRows != 1 {
		t.Fatalf("unexpected CSV route result: view=%+v summary=%+v", view, summary)
	}
	_, _ = manager.Connect(devices[0].ID)
	if _, err := manager.SendLocation(devices[0].ID); err != nil {
		t.Fatal(err)
	}
	point := session.lastPoint()
	if point.Latitude != 31.1 || point.Longitude != 121.1 || point.Ignition == nil || !*point.Ignition || point.Timestamp == nil || !point.Timestamp.Equal(time.Date(2026, 7, 23, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected first CSV point: %+v", point)
	}
}

func TestParseCSVRouteRetainsInvalidCoordinatesForGatewayQuality(t *testing.T) {
	route, summary, err := parseCSVRoute("quality-route.csv", strings.NewReader("timestamp,latitude,longitude,speed\n2026-09-01T10:00:10Z,91,121.5,40\n2026-09-01T10:00:05Z,31.1,121.4,20\n2026-09-01T10:00:10Z,31.2,121.6,50\n"))
	if err != nil {
		t.Fatal(err)
	}
	if summary.InvalidRows != 0 || len(route) != 3 {
		t.Fatalf("unexpected route summary: %+v, points=%d", summary, len(route))
	}
	if route[0].Latitude != 91 || route[0].Timestamp == nil {
		t.Fatalf("invalid coordinate was not retained: %+v", route[0])
	}
}

func boolPtr(value bool) *bool { return &value }

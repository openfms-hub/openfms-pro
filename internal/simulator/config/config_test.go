package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadAppliesDefaultsAndLoadsRoute(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "route.yaml"), "points:\n  - {timestamp: 2026-09-01T10:00:10Z, lat: 31.2, lng: 121.4, speed: 20, heading: 90, altitude: 8}\n")
	writeFile(t, filepath.Join(dir, "simulator.yaml"), `version: 1
runtime:
  mode: ci-once
scenarios:
  - name: demo
    devices:
      - name: tracker
        protocol: jtt808
        identity: {terminal_id: "13800001002"}
        route_file: route.yaml
`)

	cfg, err := Load(filepath.Join(dir, "simulator.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Gateway.Host != "localhost" || cfg.Gateway.Ports["jtt808"] != 7611 {
		t.Fatalf("unexpected gateway defaults: %+v", cfg.Gateway)
	}
	if got := cfg.Scenarios[0].Devices[0].Interval.Duration; got != 5*time.Second {
		t.Fatalf("interval = %v, want 5s", got)
	}
	if len(cfg.Scenarios[0].Devices[0].Route) != 1 {
		t.Fatal("route file was not loaded")
	}
	if got := cfg.Scenarios[0].Devices[0].Route[0].Timestamp; got == nil || !got.Equal(time.Date(2026, 9, 1, 10, 0, 10, 0, time.UTC)) {
		t.Fatalf("route timestamp = %v", got)
	}
}

func TestLoadRejectsUnknownField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "simulator.yaml")
	writeFile(t, path, "version: 1\nunknown: true\n")
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "field unknown not found") {
		t.Fatalf("expected unknown field error, got %v", err)
	}
}

func TestValidateRejectsInvalidJTTIdentity(t *testing.T) {
	cfg := validConfig()
	cfg.Scenarios[0].Devices[0].Identity.TerminalID = "MDVR-SH-002"
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "digits only") {
		t.Fatalf("expected BCD identity error, got %v", err)
	}
}

func TestValidateTeltonikaIdentityModes(t *testing.T) {
	cfg := validConfig()
	cfg.Gateway.Ports["teltonika_fmb"] = 8201
	device := &cfg.Scenarios[0].Devices[0]
	device.Protocol = "teltonika_fmb"
	device.Identity = Identity{IMEI: "DEMO-BJ-001", Mode: "demo"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("demo identity should be accepted: %v", err)
	}
	device.Identity = Identity{IMEI: "DEMO-BJ-001", Mode: "real"}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "15 digits") {
		t.Fatalf("expected real IMEI error, got %v", err)
	}
}

func TestValidateSeedPhoneBaselineAccountsForBCDPadding(t *testing.T) {
	cfg := validConfig()
	identity := &cfg.Scenarios[0].Devices[0].Identity
	identity.SeedIdentityType = "phone"
	identity.SeedNormalizedValue = "13800001002"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected padded wire identity to match phone baseline: %v", err)
	}
	identity.SeedIdentityType = "terminal_id"
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "013800001002") {
		t.Fatalf("expected terminal identity mismatch, got %v", err)
	}
}

func TestValidateRejectsDuplicateIdentity(t *testing.T) {
	cfg := validConfig()
	duplicate := cfg.Scenarios[0].Devices[0]
	duplicate.Name = "tracker-two"
	cfg.Scenarios[0].Devices = append(cfg.Scenarios[0].Devices, duplicate)
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "already used") {
		t.Fatalf("expected duplicate identity error, got %v", err)
	}
}

func TestValidateJTT808ScenarioFields(t *testing.T) {
	cfg := validConfig()
	ignition := true
	odometer := 12.3
	fuel := 50.0
	temperature := 24.0
	satellites := 9
	cfg.Scenarios[0].Devices[0].Route[0] = Point{
		Latitude:    31.2,
		Longitude:   121.4,
		Heading:     90,
		Ignition:    &ignition,
		Odometer:    &odometer,
		FuelLevel:   &fuel,
		Temperature: &temperature,
		Satellites:  &satellites,
		Alarms:      []string{"sos", "overspeed", "fatigue_driving", "positioning_fault"},
	}
	cfg.Scenarios[0].Devices[0].Route = append(cfg.Scenarios[0].Devices[0].Route, Point{Latitude: 31.3, Longitude: 121.5, Heading: 91})
	cfg.Scenarios[0].Devices[0].ReconnectAfter = []int{1}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected scenario fields to validate: %v", err)
	}
}

func TestValidateRejectsUnsupportedAlarm(t *testing.T) {
	cfg := validConfig()
	cfg.Scenarios[0].Devices[0].Route[0].Alarms = []string{"door_open"}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "unsupported alarm") {
		t.Fatalf("expected unsupported alarm error, got %v", err)
	}
}

func TestValidateRejectsInvalidReconnectPoint(t *testing.T) {
	cfg := validConfig()
	cfg.Scenarios[0].Devices[0].ReconnectAfter = []int{1}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "before final route point") {
		t.Fatalf("expected reconnect point error, got %v", err)
	}
}

func TestValidateJTT1078MediaSessionsWithoutRoute(t *testing.T) {
	cfg := validConfig()
	cfg.Gateway.Ports["jtt1078"] = 1078
	device := &cfg.Scenarios[0].Devices[0]
	device.Protocol = "jtt1078"
	device.Identity = Identity{TerminalID: "860000000002"}
	device.Route = nil
	device.MediaSessions = []MediaSession{{
		Name:              "front-camera-live",
		ChannelID:         1,
		ChannelNo:         "CH1",
		AVType:            2,
		StreamType:        0,
		StreamAddr:        "10.0.0.1:9000",
		RequestStatus:     "accepted",
		ControlStatus:     "accepted",
		PlaceholderStatus: "pending",
		RTP:               RTP{Enabled: true, Packets: 3, PayloadBytes: 160},
	}}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected jtt1078 media session to validate: %v", err)
	}
}

func TestValidateRejectsNegativeKeepaliveDuration(t *testing.T) {
	cfg := validConfig()
	cfg.Scenarios[0].Devices[0].KeepaliveDuration.Duration = -time.Second
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "keepalive_duration cannot be negative") {
		t.Fatalf("expected keepalive_duration validation error, got %v", err)
	}
}

func TestValidateRejectsRTPForUnavailableSession(t *testing.T) {
	cfg := validConfig()
	cfg.Gateway.Ports["jtt1078"] = 1078
	device := &cfg.Scenarios[0].Devices[0]
	device.Protocol = "jtt1078"
	device.Identity = Identity{TerminalID: "860000000002"}
	device.Route = nil
	device.MediaSessions = []MediaSession{{
		Name:          "cabin-camera-unavailable",
		ChannelID:     2,
		ChannelNo:     "CH2",
		AVType:        2,
		StreamType:    0,
		Result:        1,
		ControlResult: 1,
		RTP:           RTP{Enabled: true, Packets: 3, PayloadBytes: 160},
	}}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "rtp requires accepted request and control") {
		t.Fatalf("expected rtp unavailable session error, got %v", err)
	}
}

func TestValidateRejectsInvalidMediaPlaceholderStatus(t *testing.T) {
	cfg := validConfig()
	cfg.Gateway.Ports["jtt1078"] = 1078
	device := &cfg.Scenarios[0].Devices[0]
	device.Protocol = "jtt1078"
	device.Identity = Identity{TerminalID: "860000000002"}
	device.Route = nil
	device.MediaSessions = []MediaSession{{
		Name:              "front-camera-live",
		ChannelID:         1,
		ChannelNo:         "CH1",
		AVType:            2,
		StreamType:        0,
		StreamAddr:        "10.0.0.1:9000",
		PlaceholderStatus: "uploaded",
	}}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "unsupported placeholder_status") {
		t.Fatalf("expected placeholder status error, got %v", err)
	}
}

func validConfig() *Config {
	return &Config{
		Version: 1,
		Gateway: Gateway{Ports: map[string]int{"jtt808": 7611}},
		Runtime: Runtime{Mode: ModeCIOnce, TimeScale: 1},
		Scenarios: []Scenario{{Name: "demo", Devices: []Device{{
			Name: "tracker", Protocol: "jtt808", Identity: Identity{TerminalID: "13800001002"},
			Route: []Point{{Latitude: 31.2, Longitude: 121.4, Heading: 90}},
		}}}},
	}
}

func writeFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

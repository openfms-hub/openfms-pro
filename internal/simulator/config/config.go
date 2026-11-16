package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	ModeCIOnce   = "ci-once"
	ModeDemoLoop = "demo-loop"
)

type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return errors.New("duration must be a string")
	}
	parsed, err := time.ParseDuration(node.Value)
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", node.Value, err)
	}
	d.Duration = parsed
	return nil
}

type Config struct {
	Version   int        `yaml:"version"`
	Gateway   Gateway    `yaml:"gateway"`
	Runtime   Runtime    `yaml:"runtime"`
	Scenarios []Scenario `yaml:"scenarios"`
}

type Gateway struct {
	Host           string         `yaml:"host"`
	ConnectTimeout Duration       `yaml:"connect_timeout"`
	AckTimeout     Duration       `yaml:"ack_timeout"`
	Ports          map[string]int `yaml:"ports"`
}

type Runtime struct {
	Mode         string   `yaml:"mode"`
	TimeScale    float64  `yaml:"time_scale"`
	CycleDelay   Duration `yaml:"cycle_delay"`
	MaxCycles    int      `yaml:"max_cycles"`
	RandomSeed   int64    `yaml:"random_seed"`
	ShutdownTime Duration `yaml:"shutdown_timeout"`
}

type Scenario struct {
	Name    string   `yaml:"name"`
	Enabled *bool    `yaml:"enabled"`
	Devices []Device `yaml:"devices"`
}

func (s Scenario) IsEnabled() bool { return s.Enabled == nil || *s.Enabled }

type Device struct {
	Name              string         `yaml:"name"`
	Protocol          string         `yaml:"protocol"`
	Identity          Identity       `yaml:"identity"`
	Interval          Duration       `yaml:"interval"`
	HeartbeatInterval Duration       `yaml:"heartbeat_interval"`
	KeepaliveDuration Duration       `yaml:"keepalive_duration"`
	ReconnectAfter    []int          `yaml:"reconnect_after_points"`
	OfflineDuration   Duration       `yaml:"offline_duration"`
	RouteFile         string         `yaml:"route_file"`
	Route             []Point        `yaml:"route"`
	MediaSessions     []MediaSession `yaml:"media_sessions"`
}

type Identity struct {
	TerminalID          string `yaml:"terminal_id"`
	IMEI                string `yaml:"imei"`
	Mode                string `yaml:"mode"`
	SeedIdentityType    string `yaml:"seed_identity_type"`
	SeedNormalizedValue string `yaml:"seed_normalized_value"`
}

type Point struct {
	Timestamp   *time.Time `yaml:"timestamp"`
	Latitude    float64    `yaml:"lat"`
	Longitude   float64    `yaml:"lng"`
	Speed       float64    `yaml:"speed"`
	Heading     float64    `yaml:"heading"`
	Altitude    float64    `yaml:"altitude"`
	Ignition    *bool      `yaml:"ignition"`
	Odometer    *float64   `yaml:"odometer"`
	FuelLevel   *float64   `yaml:"fuel_level"`
	Temperature *float64   `yaml:"temperature"`
	Satellites  *int       `yaml:"satellites"`
	Alarms      []string   `yaml:"alarms"`
}

type MediaSession struct {
	Name              string `yaml:"name"`
	ChannelID         int    `yaml:"channel_id"`
	ChannelNo         string `yaml:"channel_no"`
	AVType            int    `yaml:"av_type"`
	StreamType        int    `yaml:"stream_type"`
	StreamAddr        string `yaml:"stream_addr"`
	RequestStatus     string `yaml:"request_status"`
	ControlStatus     string `yaml:"control_status"`
	PlaceholderStatus string `yaml:"placeholder_status"`
	Result            int    `yaml:"result"`
	ControlResult     int    `yaml:"control_result"`
	RTP               RTP    `yaml:"rtp"`
}

type RTP struct {
	Enabled      bool     `yaml:"enabled"`
	Packets      int      `yaml:"packets"`
	PayloadBytes int      `yaml:"payload_bytes"`
	Interval     Duration `yaml:"interval"`
	DataType     int      `yaml:"data_type"`
	Subpackage   int      `yaml:"subpackage"`
}

type routeDocument struct {
	Points []Point `yaml:"points"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read simulator config: %w", err)
	}
	var cfg Config
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parse simulator config: %w", err)
	}
	applyDefaults(&cfg)
	if err := loadRoutes(&cfg, filepath.Dir(path)); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Gateway.Host == "" {
		cfg.Gateway.Host = "localhost"
	}
	if cfg.Gateway.ConnectTimeout.Duration == 0 {
		cfg.Gateway.ConnectTimeout.Duration = 5 * time.Second
	}
	if cfg.Gateway.AckTimeout.Duration == 0 {
		cfg.Gateway.AckTimeout.Duration = 3 * time.Second
	}
	if cfg.Gateway.Ports == nil {
		cfg.Gateway.Ports = map[string]int{}
	}
	defaults := map[string]int{"jtt808": 7611, "jtt1078": 1078, "teltonika_fmb": 8201}
	for protocol, port := range defaults {
		if cfg.Gateway.Ports[protocol] == 0 {
			cfg.Gateway.Ports[protocol] = port
		}
	}
	if cfg.Runtime.Mode == "" {
		cfg.Runtime.Mode = ModeCIOnce
	}
	if cfg.Runtime.TimeScale == 0 {
		cfg.Runtime.TimeScale = 1
	}
	if cfg.Runtime.CycleDelay.Duration == 0 {
		cfg.Runtime.CycleDelay.Duration = 5 * time.Second
	}
	if cfg.Runtime.ShutdownTime.Duration == 0 {
		cfg.Runtime.ShutdownTime.Duration = 10 * time.Second
	}
	for i := range cfg.Scenarios {
		for j := range cfg.Scenarios[i].Devices {
			device := &cfg.Scenarios[i].Devices[j]
			if device.Interval.Duration == 0 {
				device.Interval.Duration = 5 * time.Second
			}
			if device.HeartbeatInterval.Duration == 0 {
				device.HeartbeatInterval.Duration = 30 * time.Second
			}
			if device.OfflineDuration.Duration == 0 {
				device.OfflineDuration.Duration = 3 * time.Second
			}
			for k := range device.MediaSessions {
				rtp := &device.MediaSessions[k].RTP
				if rtp.Enabled {
					if rtp.Packets == 0 {
						rtp.Packets = 3
					}
					if rtp.PayloadBytes == 0 {
						rtp.PayloadBytes = 160
					}
					if rtp.Interval.Duration == 0 {
						rtp.Interval.Duration = time.Second
					}
				}
			}
		}
	}
}

func loadRoutes(cfg *Config, baseDir string) error {
	for i := range cfg.Scenarios {
		for j := range cfg.Scenarios[i].Devices {
			device := &cfg.Scenarios[i].Devices[j]
			if device.RouteFile == "" {
				continue
			}
			if len(device.Route) > 0 {
				return fmt.Errorf("scenario %q device %q: route and route_file are mutually exclusive", cfg.Scenarios[i].Name, device.Name)
			}
			path := device.RouteFile
			if !filepath.IsAbs(path) {
				path = filepath.Join(baseDir, path)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read route for device %q: %w", device.Name, err)
			}
			var route routeDocument
			decoder := yaml.NewDecoder(bytes.NewReader(data))
			decoder.KnownFields(true)
			if err := decoder.Decode(&route); err != nil {
				return fmt.Errorf("parse route for device %q: %w", device.Name, err)
			}
			device.Route = route.Points
		}
	}
	return nil
}

func (cfg *Config) Validate() error {
	if cfg.Version != 1 {
		return fmt.Errorf("unsupported simulator config version: %d", cfg.Version)
	}
	if cfg.Runtime.Mode != ModeCIOnce && cfg.Runtime.Mode != ModeDemoLoop {
		return fmt.Errorf("runtime.mode must be %q or %q", ModeCIOnce, ModeDemoLoop)
	}
	if cfg.Runtime.TimeScale <= 0 {
		return errors.New("runtime.time_scale must be greater than zero")
	}
	if cfg.Runtime.MaxCycles < 0 {
		return errors.New("runtime.max_cycles cannot be negative")
	}
	if len(cfg.Scenarios) == 0 {
		return errors.New("at least one scenario is required")
	}
	enabledDevices := 0
	names := map[string]struct{}{}
	identities := map[string]string{}
	for _, scenario := range cfg.Scenarios {
		if strings.TrimSpace(scenario.Name) == "" {
			return errors.New("scenario name is required")
		}
		if _, exists := names[scenario.Name]; exists {
			return fmt.Errorf("duplicate scenario name %q", scenario.Name)
		}
		names[scenario.Name] = struct{}{}
		if !scenario.IsEnabled() {
			continue
		}
		for _, device := range scenario.Devices {
			enabledDevices++
			if err := validateDevice(cfg, scenario.Name, device, identities); err != nil {
				return err
			}
		}
	}
	if enabledDevices == 0 {
		return errors.New("at least one enabled device is required")
	}
	return nil
}

func validateDevice(cfg *Config, scenarioName string, device Device, identities map[string]string) error {
	prefix := fmt.Sprintf("scenario %q device %q", scenarioName, device.Name)
	if strings.TrimSpace(device.Name) == "" {
		return fmt.Errorf("scenario %q: device name is required", scenarioName)
	}
	if cfg.Gateway.Ports[device.Protocol] <= 0 || cfg.Gateway.Ports[device.Protocol] > 65535 {
		return fmt.Errorf("%s: unsupported protocol %q or invalid port", prefix, device.Protocol)
	}
	if len(device.Route) == 0 && len(device.MediaSessions) == 0 {
		return fmt.Errorf("%s: route must contain at least one point", prefix)
	}
	reconnectPoints := map[int]struct{}{}
	for _, point := range device.ReconnectAfter {
		if point <= 0 {
			return fmt.Errorf("%s: reconnect_after_points entries are 1-based and must be greater than zero", prefix)
		}
		if point >= len(device.Route) {
			return fmt.Errorf("%s: reconnect_after_points entry %d must be before final route point", prefix, point)
		}
		if _, exists := reconnectPoints[point]; exists {
			return fmt.Errorf("%s: duplicate reconnect_after_points entry %d", prefix, point)
		}
		reconnectPoints[point] = struct{}{}
	}
	if device.OfflineDuration.Duration < 0 {
		return fmt.Errorf("%s: offline_duration cannot be negative", prefix)
	}
	if device.KeepaliveDuration.Duration < 0 {
		return fmt.Errorf("%s: keepalive_duration cannot be negative", prefix)
	}
	for index, point := range device.Route {
		if point.Latitude < -90 || point.Latitude > 90 || point.Longitude < -180 || point.Longitude > 180 {
			return fmt.Errorf("%s: route point %d has invalid coordinates", prefix, index)
		}
		if point.Speed < 0 || point.Heading < 0 || point.Heading >= 360 {
			return fmt.Errorf("%s: route point %d has invalid speed or heading", prefix, index)
		}
		if point.Altitude < 0 {
			return fmt.Errorf("%s: route point %d has invalid altitude", prefix, index)
		}
		if point.Odometer != nil && *point.Odometer < 0 {
			return fmt.Errorf("%s: route point %d has invalid odometer", prefix, index)
		}
		if point.FuelLevel != nil && (*point.FuelLevel < 0 || *point.FuelLevel > 100) {
			return fmt.Errorf("%s: route point %d has invalid fuel_level", prefix, index)
		}
		if point.Temperature != nil && (*point.Temperature < -100 || *point.Temperature > 150) {
			return fmt.Errorf("%s: route point %d has invalid temperature", prefix, index)
		}
		if point.Satellites != nil && (*point.Satellites < 0 || *point.Satellites > 255) {
			return fmt.Errorf("%s: route point %d has invalid satellites", prefix, index)
		}
		for _, alarm := range point.Alarms {
			if !isSupportedAlarm(alarm) {
				return fmt.Errorf("%s: route point %d has unsupported alarm %q", prefix, index, alarm)
			}
		}
	}
	for index, session := range device.MediaSessions {
		if err := validateMediaSession(prefix, index, session); err != nil {
			return err
		}
	}
	identity, observedIdentity, err := validateIdentity(device.Protocol, device.Identity)
	if err != nil {
		return fmt.Errorf("%s: %w", prefix, err)
	}
	key := device.Protocol + ":" + identity
	if owner, exists := identities[key]; exists {
		return fmt.Errorf("%s: identity is already used by %q", prefix, owner)
	}
	identities[key] = device.Name
	if err := validateSeedBaseline(device.Protocol, device.Identity, observedIdentity); err != nil {
		return fmt.Errorf("%s: %w", prefix, err)
	}
	return nil
}

func validateMediaSession(prefix string, index int, session MediaSession) error {
	if strings.TrimSpace(session.Name) == "" {
		return fmt.Errorf("%s: media session %d name is required", prefix, index)
	}
	if session.ChannelID <= 0 || session.ChannelID > 255 {
		return fmt.Errorf("%s: media session %d channel_id must be 1..255", prefix, index)
	}
	if session.ChannelNo == "" {
		return fmt.Errorf("%s: media session %d channel_no is required", prefix, index)
	}
	if session.AVType < 0 || session.AVType > 255 || session.StreamType < 0 || session.StreamType > 255 {
		return fmt.Errorf("%s: media session %d has invalid av_type or stream_type", prefix, index)
	}
	if session.Result < 0 || session.Result > 255 || session.ControlResult < 0 || session.ControlResult > 255 {
		return fmt.Errorf("%s: media session %d has invalid result", prefix, index)
	}
	if session.Result == 0 && strings.TrimSpace(session.StreamAddr) == "" {
		return fmt.Errorf("%s: media session %d stream_addr is required for accepted request", prefix, index)
	}
	if err := validateRTP(prefix, index, session); err != nil {
		return err
	}
	for _, status := range []struct {
		name  string
		value string
	}{
		{"request_status", session.RequestStatus},
		{"control_status", session.ControlStatus},
		{"placeholder_status", session.PlaceholderStatus},
	} {
		if !isSupportedMediaStatus(status.value) {
			return fmt.Errorf("%s: media session %d has unsupported %s %q", prefix, index, status.name, status.value)
		}
	}
	return nil
}

func validateRTP(prefix string, index int, session MediaSession) error {
	if !session.RTP.Enabled {
		return nil
	}
	if session.Result != 0 || session.ControlResult != 0 {
		return fmt.Errorf("%s: media session %d rtp requires accepted request and control", prefix, index)
	}
	if session.RTP.Packets <= 0 || session.RTP.Packets > 100 {
		return fmt.Errorf("%s: media session %d rtp.packets must be 1..100", prefix, index)
	}
	if session.RTP.PayloadBytes <= 0 || session.RTP.PayloadBytes > 1400 {
		return fmt.Errorf("%s: media session %d rtp.payload_bytes must be 1..1400", prefix, index)
	}
	if session.RTP.Interval.Duration < 0 {
		return fmt.Errorf("%s: media session %d rtp.interval cannot be negative", prefix, index)
	}
	if session.RTP.DataType < 0 || session.RTP.DataType > 15 || session.RTP.Subpackage < 0 || session.RTP.Subpackage > 15 {
		return fmt.Errorf("%s: media session %d rtp data_type and subpackage must be 0..15", prefix, index)
	}
	return nil
}

func isSupportedMediaStatus(status string) bool {
	switch status {
	case "", "accepted", "pending", "unavailable", "failed":
		return true
	default:
		return false
	}
}

func isSupportedAlarm(alarm string) bool {
	switch alarm {
	case "sos", "overspeed", "fatigue_driving", "positioning_fault", "vibration", "power_off":
		return true
	default:
		return false
	}
}

func validateIdentity(protocol string, identity Identity) (string, string, error) {
	switch protocol {
	case "jtt808", "jtt1078":
		value := identity.TerminalID
		if len(value) < 7 || len(value) > 12 {
			return "", "", errors.New("terminal_id must contain 7 to 12 digits")
		}
		if _, err := strconv.ParseUint(value, 10, 64); err != nil {
			return "", "", errors.New("terminal_id must contain digits only")
		}
		return value, fmt.Sprintf("%012s", value), nil
	case "teltonika_fmb":
		if identity.IMEI == "" {
			return "", "", errors.New("imei is required")
		}
		if identity.Mode == "real" {
			if len(identity.IMEI) != 15 {
				return "", "", errors.New("real Teltonika imei must contain 15 digits")
			}
			if _, err := strconv.ParseUint(identity.IMEI, 10, 64); err != nil {
				return "", "", errors.New("real Teltonika imei must contain digits only")
			}
		} else if identity.Mode != "" && identity.Mode != "demo" {
			return "", "", errors.New("Teltonika identity mode must be demo or real")
		}
		return identity.IMEI, identity.IMEI, nil
	default:
		return "", "", fmt.Errorf("unsupported protocol %q", protocol)
	}
}

func validateSeedBaseline(protocol string, identity Identity, observed string) error {
	if identity.SeedIdentityType == "" && identity.SeedNormalizedValue == "" {
		return nil
	}
	if identity.SeedIdentityType == "" || identity.SeedNormalizedValue == "" {
		return errors.New("seed_identity_type and seed_normalized_value must be set together")
	}
	normalized := strings.TrimSpace(observed)
	switch identity.SeedIdentityType {
	case "phone", "msisdn":
		normalized = strings.TrimLeft(normalized, "0")
		if normalized == "" {
			normalized = "0"
		}
	case "terminal_id":
	case "imei":
		if protocol != "teltonika_fmb" && identity.IMEI == "" {
			return errors.New("imei seed baseline requires an imei observed by the protocol")
		}
		normalized = identity.IMEI
	default:
		return fmt.Errorf("unsupported seed_identity_type %q", identity.SeedIdentityType)
	}
	if normalized != identity.SeedNormalizedValue {
		return fmt.Errorf("wire identity normalizes to %q for seed type %q, want %q", normalized, identity.SeedIdentityType, identity.SeedNormalizedValue)
	}
	return nil
}

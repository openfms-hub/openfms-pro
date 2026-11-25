package runtime

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt808"
	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
	"github.com/openfms-hub/open-fms/internal/simulator/jtt808client"
)

const (
	maxDevices         = 50
	maxEventsPerDevice = 250
	defaultTCPTimeout  = 60
	defaultAPN         = "openfms"
)

var (
	ErrNotFound = errors.New("simulator device not found")
	ErrConflict = errors.New("simulator device state conflict")
)

type Event struct {
	ID         uint64    `json:"id"`
	DeviceID   string    `json:"device_id"`
	OccurredAt time.Time `json:"occurred_at"`
	Direction  string    `json:"direction"`
	Protocol   string    `json:"protocol"`
	MessageID  string    `json:"message_id,omitempty"`
	Summary    string    `json:"summary"`
	Result     string    `json:"result"`
	LatencyMS  int64     `json:"latency_ms,omitempty"`
	Error      string    `json:"error,omitempty"`
}

type Scenario struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	PointCount  int    `json:"point_count"`
	Template    string `json:"template"`
}

type GenerateRequest struct {
	GatewayHost           string `json:"gateway_host"`
	GatewayPort           int    `json:"gateway_port"`
	Protocol              string `json:"protocol"`
	Count                 int    `json:"count"`
	IdentityStart         string `json:"identity_start"`
	ReportIntervalSeconds int    `json:"report_interval_seconds"`
	Scenario              string `json:"scenario"`
}

type DeviceSettingsRequest struct {
	Scenario              string              `json:"scenario"`
	ReportIntervalSeconds int                 `json:"report_interval_seconds"`
	Ignition              *bool               `json:"ignition"`
	Registration          RegistrationProfile `json:"registration"`
	TerminalParameters    map[string]any      `json:"terminal_parameters"`
}

type FaultRequest struct {
	Fault   string `json:"fault"`
	Enabled *bool  `json:"enabled"`
}

type RegistrationProfile struct {
	ProtocolVersion   string `json:"protocol_version"`
	ProvinceID        uint16 `json:"province_id"`
	CityID            uint16 `json:"city_id"`
	ManufacturerID    string `json:"manufacturer_id"`
	TerminalModel     string `json:"terminal_model"`
	TerminalID        string `json:"terminal_id"`
	PlateColor        byte   `json:"plate_color"`
	VehicleIdentifier string `json:"vehicle_identifier"`
}

type MediaCapability struct {
	Protocol     string         `json:"protocol"`
	GatewayPort  int            `json:"gateway_port"`
	ChannelCount int            `json:"channel_count"`
	Channels     []MediaChannel `json:"channels"`
}

type MediaChannel struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type RouteSummary struct {
	Name         string   `json:"name"`
	Source       string   `json:"source"`
	PointCount   int      `json:"point_count"`
	StartTime    string   `json:"start_time,omitempty"`
	EndTime      string   `json:"end_time,omitempty"`
	MinLatitude  float64  `json:"min_latitude,omitempty"`
	MaxLatitude  float64  `json:"max_latitude,omitempty"`
	MinLongitude float64  `json:"min_longitude,omitempty"`
	MaxLongitude float64  `json:"max_longitude,omitempty"`
	MinSpeed     float64  `json:"min_speed,omitempty"`
	MaxSpeed     float64  `json:"max_speed,omitempty"`
	InvalidRows  int      `json:"invalid_rows"`
	Warnings     []string `json:"warnings,omitempty"`
}

type DeviceView struct {
	ID                    string              `json:"id"`
	Name                  string              `json:"name"`
	DeviceType            string              `json:"device_type"`
	Protocol              string              `json:"protocol"`
	SignalingProtocol     string              `json:"signaling_protocol"`
	MediaProtocol         string              `json:"media_protocol"`
	MediaGatewayPort      int                 `json:"media_gateway_port"`
	Identity              string              `json:"identity"`
	GatewayHost           string              `json:"gateway_host"`
	GatewayPort           int                 `json:"gateway_port"`
	ConnectionStatus      string              `json:"connection_status"`
	ReportingStatus       string              `json:"reporting_status"`
	ReportIntervalSeconds int                 `json:"report_interval_seconds"`
	Scenario              string              `json:"scenario"`
	RouteSource           string              `json:"route_source"`
	Ignition              bool                `json:"ignition"`
	Registration          RegistrationProfile `json:"registration"`
	TerminalParameters    map[string]any      `json:"terminal_parameters"`
	MediaCapability       MediaCapability     `json:"media_capability"`
	Faults                map[string]bool     `json:"faults"`
	RouteSummary          RouteSummary        `json:"route_summary"`
	RouteIndex            int                 `json:"route_index"`
	Latitude              float64             `json:"latitude"`
	Longitude             float64             `json:"longitude"`
	Speed                 float64             `json:"speed"`
	LastSentAt            *time.Time          `json:"last_sent_at,omitempty"`
	LastReceivedAt        *time.Time          `json:"last_received_at,omitempty"`
	LastError             string              `json:"last_error,omitempty"`
	EventCount            int                 `json:"event_count"`
}

type wireSession interface {
	Done() <-chan struct{}
	Close() error
	ReportInterval() time.Duration
	SetReportInterval(time.Duration)
	TerminalParameters() map[string]any
	SetTerminalParameters(map[string]any)
	SetHeartbeatEnabled(bool)
	SendLocation(context.Context, simulatorconfig.Point) error
}

type dialSession func(context.Context, jtt808client.Options) (wireSession, error)

type Device struct {
	mu               sync.Mutex
	view             DeviceView
	route            []simulatorconfig.Point
	events           []Event
	session          wireSession
	reportCancel     context.CancelFunc
	desiredConnected bool
	desiredReporting bool
	connectionEpoch  uint64
	reconnectCancel  context.CancelFunc
}

type Manager struct {
	ctx               context.Context
	cancel            context.CancelFunc
	mu                sync.RWMutex
	devices           map[string]*Device
	order             []string
	subscribers       map[uint64]chan Event
	subscriberSeq     uint64
	eventSeq          atomic.Uint64
	dial              dialSession
	credentialCache   jtt808client.CredentialCache
	scenarios         map[string][]simulatorconfig.Point
	reconnectBackoffs []time.Duration
}

type Option func(*Manager)

func WithDialer(dial dialSession) Option { return func(m *Manager) { m.dial = dial } }
func WithCredentialCache(cache jtt808client.CredentialCache) Option {
	return func(m *Manager) { m.credentialCache = cache }
}
func WithReconnectBackoffs(backoffs []time.Duration) Option {
	return func(m *Manager) { m.reconnectBackoffs = append([]time.Duration(nil), backoffs...) }
}

func NewManager(opts ...Option) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{
		ctx: ctx, cancel: cancel,
		devices:           make(map[string]*Device),
		subscribers:       make(map[uint64]chan Event),
		scenarios:         builtInScenarios(),
		reconnectBackoffs: []time.Duration{250 * time.Millisecond, 500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second},
		dial: func(ctx context.Context, opts jtt808client.Options) (wireSession, error) {
			return jtt808client.Dial(ctx, opts)
		},
	}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

func (m *Manager) Scenarios() []Scenario {
	return []Scenario{
		{ID: "normal", Name: "正常在线车辆", Description: "注册、鉴权、心跳和周期定位的标准城市路线", PointCount: len(m.scenarios["normal"]), Template: "normal"},
		{ID: "unknown-device", Name: "未知设备", Description: "使用未建档身份验证治理链路", PointCount: len(m.scenarios["unknown-device"]), Template: "unknown"},
		{ID: "disconnect", Name: "断线设备", Description: "连接后可用于验证主动断线和 Gateway session 收口", PointCount: len(m.scenarios["disconnect"]), Template: "disconnect"},
		{ID: "weak-network", Name: "弱网设备", Description: "周期上报带轻量延迟抖动，观察 ACK 延迟和最近上报时间", PointCount: len(m.scenarios["weak-network"]), Template: "weak_network"},
		{ID: "parked", Name: "停车熄火", Description: "固定位置、速度为零、点火状态关闭", PointCount: len(m.scenarios["parked"]), Template: "parked"},
		{ID: "overspeed", Name: "超速行驶", Description: "持续高速度路线，用于验证超速告警策略", PointCount: len(m.scenarios["overspeed"]), Template: "overspeed"},
		{ID: "sos", Name: "SOS 场景", Description: "位置上报携带 SOS 报警位，用于验证告警链路", PointCount: len(m.scenarios["sos"]), Template: "sos"},
	}
}

func (m *Manager) Generate(req GenerateRequest) ([]DeviceView, error) {
	req = normalizeGenerateRequest(req)
	if err := validateGenerate(req, m.scenarios); err != nil {
		return nil, err
	}
	m.mu.Lock()
	for _, device := range m.devices {
		device.mu.Lock()
		busy := device.view.ConnectionStatus == "online" || device.view.ConnectionStatus == "connecting"
		device.mu.Unlock()
		if busy {
			m.mu.Unlock()
			return nil, fmt.Errorf("%w: disconnect devices before generating a new batch", ErrConflict)
		}
	}
	m.devices = make(map[string]*Device, req.Count)
	m.order = make([]string, 0, req.Count)
	start, _ := strconv.ParseUint(req.IdentityStart, 10, 64)
	width := len(req.IdentityStart)
	for i := 0; i < req.Count; i++ {
		id := fmt.Sprintf("sim-%03d", i+1)
		identity := fmt.Sprintf("%0*d", width, start+uint64(i))
		route := append([]simulatorconfig.Point(nil), m.scenarios[req.Scenario]...)
		point := route[0]
		registration := defaultRegistrationProfile(identity)
		ignition := defaultIgnitionForScenario(req.Scenario)
		device := &Device{view: DeviceView{
			ID: id, Name: fmt.Sprintf("模拟终端 %03d", i+1), DeviceType: "mdvr",
			Protocol: req.Protocol, SignalingProtocol: "JT/T 808-2019", MediaProtocol: "JT/T 1078",
			MediaGatewayPort: 1078,
			Identity:         identity, GatewayHost: req.GatewayHost, GatewayPort: req.GatewayPort,
			ConnectionStatus: "disconnected", ReportingStatus: "stopped",
			ReportIntervalSeconds: req.ReportIntervalSeconds, Scenario: req.Scenario, RouteSource: "built_in",
			Ignition: ignition, Registration: registration, TerminalParameters: defaultTerminalParameters(req.ReportIntervalSeconds, req.GatewayHost, req.GatewayPort),
			MediaCapability: defaultMediaCapability(), Faults: map[string]bool{}, RouteSummary: summarizeRoute(req.Scenario, "built_in", route, 0),
			Latitude: point.Latitude, Longitude: point.Longitude, Speed: point.Speed,
		}, route: route}
		m.devices[id] = device
		m.order = append(m.order, id)
	}
	m.mu.Unlock()
	return m.Devices(), nil
}

func (m *Manager) Devices() []DeviceView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	views := make([]DeviceView, 0, len(m.order))
	for _, id := range m.order {
		views = append(views, snapshot(m.devices[id]))
	}
	return views
}

func (m *Manager) Device(id string) (DeviceView, error) {
	device, err := m.lookup(id)
	if err != nil {
		return DeviceView{}, err
	}
	return snapshot(device), nil
}

func (m *Manager) Connect(id string) (DeviceView, error) {
	device, err := m.lookup(id)
	if err != nil {
		return DeviceView{}, err
	}
	device.mu.Lock()
	if device.view.ConnectionStatus != "disconnected" && device.view.ConnectionStatus != "error" {
		device.mu.Unlock()
		return DeviceView{}, fmt.Errorf("%w: device is %s", ErrConflict, device.view.ConnectionStatus)
	}
	device.view.ConnectionStatus = "connecting"
	device.view.LastError = ""
	device.connectionEpoch++
	epoch := device.connectionEpoch
	device.desiredConnected = true
	view := device.view
	authToken := ""
	if view.Faults != nil && view.Faults["bad_auth"] {
		authToken = "invalid-token"
	}
	device.mu.Unlock()
	m.appendSystemEvent(id, "connecting to gateway", "pending", "")
	session, err := m.dial(m.ctx, jtt808client.Options{
		Host: view.GatewayHost, Port: view.GatewayPort, Identity: view.Identity,
		Registration:    toWireRegistration(view.Registration),
		AuthToken:       authToken,
		CredentialCache: m.credentialCache,
		ConnectTimeout:  5 * time.Second, AckTimeout: 3 * time.Second,
		ReportInterval: time.Duration(view.ReportIntervalSeconds) * time.Second,
		OnEvent:        func(event jtt808client.Event) { m.handleWireEvent(id, event) },
	})
	device.mu.Lock()
	if device.connectionEpoch != epoch || !device.desiredConnected || m.ctx.Err() != nil {
		device.mu.Unlock()
		if session != nil {
			_ = session.Close()
		}
		return DeviceView{}, context.Canceled
	}
	if err != nil {
		device.desiredConnected = false
		device.view.ConnectionStatus = "error"
		device.view.LastError = err.Error()
		result := device.view
		device.mu.Unlock()
		m.appendSystemEvent(id, "gateway connection failed", "failed", err.Error())
		return result, err
	}
	device.session = session
	device.desiredConnected = true
	if device.view.Faults["stop_heartbeat"] {
		session.SetHeartbeatEnabled(false)
	}
	device.view.ConnectionStatus = "online"
	device.view.TerminalParameters = session.TerminalParameters()
	result := device.view
	device.mu.Unlock()
	m.appendSystemEvent(id, "device connected", "succeeded", "")
	go m.watchSession(id, session)
	return result, nil
}

func (m *Manager) Disconnect(id string) (DeviceView, error) {
	device, err := m.lookup(id)
	if err != nil {
		return DeviceView{}, err
	}
	device.mu.Lock()
	device.desiredConnected = false
	device.desiredReporting = false
	device.connectionEpoch++
	if device.reconnectCancel != nil {
		device.reconnectCancel()
		device.reconnectCancel = nil
	}
	if device.reportCancel != nil {
		device.reportCancel()
		device.reportCancel = nil
	}
	session := device.session
	device.session = nil
	device.view.ReportingStatus = "stopped"
	device.view.ConnectionStatus = "disconnected"
	device.mu.Unlock()
	if session != nil {
		_ = session.Close()
	}
	m.appendSystemEvent(id, "device disconnected", "succeeded", "")
	return snapshot(device), nil
}

func (m *Manager) StartReporting(id string) (DeviceView, error) {
	device, err := m.lookup(id)
	if err != nil {
		return DeviceView{}, err
	}
	device.mu.Lock()
	if device.view.ConnectionStatus != "online" || device.session == nil {
		device.mu.Unlock()
		return DeviceView{}, fmt.Errorf("%w: device is not online", ErrConflict)
	}
	if device.view.Faults != nil && device.view.Faults["stop_positioning"] {
		device.mu.Unlock()
		return DeviceView{}, fmt.Errorf("%w: positioning fault is active", ErrConflict)
	}
	if device.reportCancel != nil {
		device.mu.Unlock()
		return DeviceView{}, fmt.Errorf("%w: reporting already started", ErrConflict)
	}
	ctx, cancel := context.WithCancel(m.ctx)
	device.reportCancel = cancel
	device.desiredReporting = true
	device.view.ReportingStatus = "reporting"
	device.mu.Unlock()
	m.appendSystemEvent(id, "periodic reporting started", "succeeded", "")
	go m.reportLoop(ctx, id, device)
	return snapshot(device), nil
}

func (m *Manager) StopReporting(id string) (DeviceView, error) {
	device, err := m.lookup(id)
	if err != nil {
		return DeviceView{}, err
	}
	device.mu.Lock()
	device.desiredReporting = false
	if device.reportCancel != nil {
		device.reportCancel()
		device.reportCancel = nil
	}
	device.view.ReportingStatus = "stopped"
	device.mu.Unlock()
	m.appendSystemEvent(id, "periodic reporting stopped", "succeeded", "")
	return snapshot(device), nil
}

func (m *Manager) SendLocation(id string) (DeviceView, error) {
	device, err := m.lookup(id)
	if err != nil {
		return DeviceView{}, err
	}
	session, point, err := currentSessionAndPoint(device, nil)
	if err != nil {
		return DeviceView{}, err
	}
	ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
	err = session.SendLocation(ctx, point)
	cancel()
	if err != nil {
		m.recordDeviceError(device, id, err)
		return snapshot(device), err
	}
	m.advanceRoute(device, point)
	return snapshot(device), nil
}

func (m *Manager) TriggerAlert(id, alert string) (DeviceView, error) {
	if alert != "sos" && alert != "overspeed" && alert != "positioning_fault" {
		return DeviceView{}, fmt.Errorf("unsupported alert: %s", alert)
	}
	device, err := m.lookup(id)
	if err != nil {
		return DeviceView{}, err
	}
	session, point, err := currentSessionAndPoint(device, []string{alert})
	if err != nil {
		return DeviceView{}, err
	}
	ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
	err = session.SendLocation(ctx, point)
	cancel()
	if err != nil {
		m.recordDeviceError(device, id, err)
		return snapshot(device), err
	}
	return snapshot(device), nil
}

func (m *Manager) InjectFault(id string, req FaultRequest) (DeviceView, error) {
	device, err := m.lookup(id)
	if err != nil {
		return DeviceView{}, err
	}
	fault := strings.TrimSpace(req.Fault)
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	switch fault {
	case "disconnect":
		if !enabled {
			return snapshot(device), nil
		}
		view, err := m.Disconnect(id)
		if err != nil {
			return view, err
		}
		m.appendSystemEvent(id, "fault injected: tcp disconnected", "succeeded", "")
		return view, nil
	case "stop_heartbeat":
		device.mu.Lock()
		if device.view.Faults == nil {
			device.view.Faults = map[string]bool{}
		}
		device.view.Faults[fault] = enabled
		session := device.session
		if session != nil {
			session.SetHeartbeatEnabled(!enabled)
		}
		device.mu.Unlock()
		m.appendSystemEvent(id, fmt.Sprintf("fault injected: heartbeat enabled=%v", !enabled), "succeeded", "")
		return snapshot(device), nil
	case "stop_positioning":
		device.mu.Lock()
		if device.view.Faults == nil {
			device.view.Faults = map[string]bool{}
		}
		device.view.Faults[fault] = enabled
		if enabled {
			device.desiredReporting = false
			if device.reportCancel != nil {
				device.reportCancel()
				device.reportCancel = nil
				device.view.ReportingStatus = "stopped"
			}
		}
		device.mu.Unlock()
		m.appendSystemEvent(id, fmt.Sprintf("fault injected: positioning stopped=%v", enabled), "succeeded", "")
		return snapshot(device), nil
	case "bad_auth":
		device.mu.Lock()
		if device.view.ConnectionStatus == "online" || device.view.ConnectionStatus == "connecting" {
			device.mu.Unlock()
			return DeviceView{}, fmt.Errorf("%w: disconnect before toggling bad authentication", ErrConflict)
		}
		if device.view.Faults == nil {
			device.view.Faults = map[string]bool{}
		}
		device.view.Faults[fault] = enabled
		device.mu.Unlock()
		m.appendSystemEvent(id, fmt.Sprintf("fault injected: bad authentication=%v", enabled), "succeeded", "")
		return snapshot(device), nil
	case "abnormal_location":
		if !enabled {
			return snapshot(device), nil
		}
		session, _, err := currentSessionAndPoint(device, []string{"positioning_fault"})
		if err != nil {
			return DeviceView{}, err
		}
		point := simulatorconfig.Point{Latitude: 0, Longitude: 0, Speed: 999, Heading: 0, Altitude: 0, Alarms: []string{"positioning_fault"}}
		ignition := true
		point.Ignition = &ignition
		ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
		err = session.SendLocation(ctx, point)
		cancel()
		if err != nil {
			m.recordDeviceError(device, id, err)
			return snapshot(device), err
		}
		m.advanceRoute(device, point)
		m.appendSystemEvent(id, "fault injected: abnormal location lat=0 lng=0 speed=999", "succeeded", "")
		return snapshot(device), nil
	default:
		return DeviceView{}, fmt.Errorf("unsupported fault: %s", fault)
	}
}

func (m *Manager) ApplySettings(id string, req DeviceSettingsRequest) (DeviceView, error) {
	device, err := m.lookup(id)
	if err != nil {
		return DeviceView{}, err
	}
	device.mu.Lock()
	defer device.mu.Unlock()
	if req.ReportIntervalSeconds != 0 {
		if req.ReportIntervalSeconds < 1 || req.ReportIntervalSeconds > 3600 {
			return DeviceView{}, errors.New("report_interval_seconds must be between 1 and 3600")
		}
		device.view.ReportIntervalSeconds = req.ReportIntervalSeconds
		if device.view.TerminalParameters == nil {
			device.view.TerminalParameters = defaultTerminalParameters(req.ReportIntervalSeconds, device.view.GatewayHost, device.view.GatewayPort)
		}
		mergeTerminalParameters(device.view.TerminalParameters, map[string]any{"interval_seconds": req.ReportIntervalSeconds})
		if device.session != nil {
			device.session.SetReportInterval(time.Duration(req.ReportIntervalSeconds) * time.Second)
			device.view.TerminalParameters = device.session.TerminalParameters()
		}
	}
	if req.TerminalParameters != nil {
		params, err := normalizeTerminalParameters(req.TerminalParameters)
		if err != nil {
			return DeviceView{}, err
		}
		if device.view.TerminalParameters == nil {
			device.view.TerminalParameters = defaultTerminalParameters(device.view.ReportIntervalSeconds, device.view.GatewayHost, device.view.GatewayPort)
		}
		mergeTerminalParameters(device.view.TerminalParameters, params)
		if intervalSeconds, ok := intParam(params["interval_seconds"]); ok {
			device.view.ReportIntervalSeconds = intervalSeconds
		}
		if device.session != nil {
			device.session.SetTerminalParameters(params)
			device.view.TerminalParameters = device.session.TerminalParameters()
			device.view.ReportIntervalSeconds = int(device.session.ReportInterval().Seconds())
		}
	}
	if req.Ignition != nil {
		device.view.Ignition = *req.Ignition
	}
	if strings.TrimSpace(req.Scenario) != "" && req.Scenario != device.view.Scenario {
		if device.view.ReportingStatus == "reporting" {
			return DeviceView{}, fmt.Errorf("%w: stop reporting before switching scenario", ErrConflict)
		}
		route, ok := m.scenarios[req.Scenario]
		if !ok {
			return DeviceView{}, errors.New("unknown simulator scenario")
		}
		device.route = append([]simulatorconfig.Point(nil), route...)
		point := device.route[0]
		device.view.Scenario = req.Scenario
		device.view.RouteSource = "built_in"
		device.view.RouteIndex = 0
		device.view.RouteSummary = summarizeRoute(req.Scenario, "built_in", device.route, 0)
		device.view.Latitude, device.view.Longitude, device.view.Speed = point.Latitude, point.Longitude, point.Speed
		device.view.Ignition = defaultIgnitionForScenario(req.Scenario)
	}
	if !isZeroRegistration(req.Registration) {
		profile, err := normalizeRegistrationProfile(device.view.Identity, req.Registration)
		if err != nil {
			return DeviceView{}, err
		}
		if device.view.ConnectionStatus == "online" {
			return DeviceView{}, fmt.Errorf("%w: disconnect before changing registration profile", ErrConflict)
		}
		device.view.Registration = profile
	}
	return device.view, nil
}

func (m *Manager) ApplyRouteCSV(id, name string, reader io.Reader) (DeviceView, RouteSummary, error) {
	device, err := m.lookup(id)
	if err != nil {
		return DeviceView{}, RouteSummary{}, err
	}
	route, summary, err := parseCSVRoute(name, reader)
	if err != nil {
		return DeviceView{}, RouteSummary{}, err
	}
	device.mu.Lock()
	defer device.mu.Unlock()
	if device.view.ReportingStatus == "reporting" {
		return DeviceView{}, RouteSummary{}, fmt.Errorf("%w: stop reporting before applying CSV route", ErrConflict)
	}
	device.route = route
	point := route[0]
	device.view.Scenario = "csv-route"
	device.view.RouteSource = "csv"
	device.view.RouteIndex = 0
	device.view.RouteSummary = summary
	device.view.Latitude, device.view.Longitude, device.view.Speed = point.Latitude, point.Longitude, point.Speed
	return device.view, summary, nil
}

func (m *Manager) Events(id string) ([]Event, error) {
	device, err := m.lookup(id)
	if err != nil {
		return nil, err
	}
	device.mu.Lock()
	defer device.mu.Unlock()
	return append([]Event(nil), device.events...), nil
}

func (m *Manager) ClearEvents() {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, device := range m.devices {
		device.mu.Lock()
		device.events = nil
		device.view.EventCount = 0
		device.mu.Unlock()
	}
}

func (m *Manager) Subscribe() (<-chan Event, func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subscriberSeq++
	id := m.subscriberSeq
	ch := make(chan Event, 64)
	m.subscribers[id] = ch
	return ch, func() { m.mu.Lock(); delete(m.subscribers, id); m.mu.Unlock() }
}

func (m *Manager) Shutdown() {
	m.cancel()
	m.mu.RLock()
	devices := make([]*Device, 0, len(m.devices))
	for _, device := range m.devices {
		devices = append(devices, device)
	}
	m.mu.RUnlock()
	for _, device := range devices {
		device.mu.Lock()
		device.desiredConnected = false
		device.desiredReporting = false
		device.connectionEpoch++
		if device.reconnectCancel != nil {
			device.reconnectCancel()
			device.reconnectCancel = nil
		}
		if device.reportCancel != nil {
			device.reportCancel()
		}
		session := device.session
		device.mu.Unlock()
		if session != nil {
			_ = session.Close()
		}
	}
}

func (m *Manager) reportLoop(ctx context.Context, id string, device *Device) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		session, point, err := currentSessionAndPoint(device, nil)
		if err != nil {
			return
		}
		if delay := reportDelay(device); delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-session.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
		select {
		case <-ctx.Done():
			return
		default:
		}
		sendCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err = session.SendLocation(sendCtx, point)
		cancel()
		if err != nil {
			if ctx.Err() == nil {
				m.recordDeviceError(device, id, err)
			}
			return
		}
		m.advanceRoute(device, point)
		if shouldAutoDisconnect(device) {
			_, _ = m.Disconnect(id)
			m.appendSystemEvent(id, "scenario action: disconnected after location report", "succeeded", "")
			return
		}
		interval := session.ReportInterval()
		if interval <= 0 {
			interval = 5 * time.Second
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-session.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (m *Manager) watchSession(id string, session wireSession) {
	<-session.Done()
	device, err := m.lookup(id)
	if err != nil {
		return
	}
	device.mu.Lock()
	if device.session != session {
		device.mu.Unlock()
		return
	}
	if device.reportCancel != nil {
		device.reportCancel()
		device.reportCancel = nil
	}
	device.session = nil
	epoch := device.connectionEpoch
	shouldReconnect := device.desiredConnected && m.ctx.Err() == nil
	if shouldReconnect {
		device.view.ConnectionStatus = "connecting"
	} else {
		device.view.ConnectionStatus = "disconnected"
	}
	device.view.ReportingStatus = "stopped"
	device.mu.Unlock()
	m.appendSystemEvent(id, "gateway connection closed", "completed", "")
	if shouldReconnect {
		go m.reconnectLoop(id, device, epoch)
	}
}

func (m *Manager) reconnectLoop(id string, device *Device, epoch uint64) {
	ctx, cancel := context.WithCancel(m.ctx)
	device.mu.Lock()
	if !device.desiredConnected || device.session != nil || device.connectionEpoch != epoch {
		device.mu.Unlock()
		cancel()
		return
	}
	if device.reconnectCancel != nil {
		device.reconnectCancel()
	}
	device.reconnectCancel = cancel
	device.mu.Unlock()
	defer cancel()

	for attempt, delay := range m.reconnectBackoffs {
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}

		device.mu.Lock()
		if !device.desiredConnected || device.session != nil || device.connectionEpoch != epoch || ctx.Err() != nil {
			device.mu.Unlock()
			return
		}
		view := device.view
		authToken := ""
		if view.Faults != nil && view.Faults["bad_auth"] {
			authToken = "invalid-token"
		}
		device.mu.Unlock()

		m.appendSystemEvent(id, fmt.Sprintf("reconnecting to gateway attempt=%d", attempt+1), "pending", "")
		session, err := m.dial(m.ctx, jtt808client.Options{
			Host: view.GatewayHost, Port: view.GatewayPort, Identity: view.Identity,
			Registration: toWireRegistration(view.Registration), AuthToken: authToken, CredentialCache: m.credentialCache,
			ConnectTimeout: 5 * time.Second, AckTimeout: 3 * time.Second,
			ReportInterval: time.Duration(view.ReportIntervalSeconds) * time.Second,
			OnEvent:        func(event jtt808client.Event) { m.handleWireEvent(id, event) },
		})
		if err != nil {
			m.appendSystemEvent(id, "gateway reconnect failed", "failed", err.Error())
			continue
		}

		device.mu.Lock()
		if !device.desiredConnected || device.session != nil || device.connectionEpoch != epoch || ctx.Err() != nil {
			device.mu.Unlock()
			_ = session.Close()
			return
		}
		device.session = session
		device.reconnectCancel = nil
		device.view.ConnectionStatus = "online"
		device.view.LastError = ""
		device.view.TerminalParameters = session.TerminalParameters()
		if device.view.Faults["stop_heartbeat"] {
			session.SetHeartbeatEnabled(false)
		}
		if device.desiredReporting && !device.view.Faults["stop_positioning"] {
			reportCtx, reportCancel := context.WithCancel(m.ctx)
			device.reportCancel = reportCancel
			device.view.ReportingStatus = "reporting"
			go m.reportLoop(reportCtx, id, device)
		}
		device.mu.Unlock()
		m.appendSystemEvent(id, "gateway reconnect succeeded", "succeeded", "")
		go m.watchSession(id, session)
		return
	}

	device.mu.Lock()
	if device.session == nil && device.desiredConnected && device.connectionEpoch == epoch && ctx.Err() == nil {
		device.desiredConnected = false
		device.reconnectCancel = nil
		device.view.ConnectionStatus = "error"
		device.view.LastError = "gateway reconnect attempts exhausted"
	}
	device.mu.Unlock()
	m.appendSystemEvent(id, "gateway reconnect attempts exhausted", "failed", "")
}

func (m *Manager) handleWireEvent(id string, wire jtt808client.Event) {
	device, err := m.lookup(id)
	if err != nil {
		return
	}
	event := Event{ID: m.eventSeq.Add(1), DeviceID: id, OccurredAt: wire.OccurredAt, Direction: wire.Direction,
		Protocol: "jtt808", MessageID: wire.MessageID, Summary: wire.Summary, Result: wire.Result,
		LatencyMS: wire.LatencyMS, Error: wire.Error}
	device.mu.Lock()
	if wire.Direction == "device_to_gateway" {
		at := wire.OccurredAt
		device.view.LastSentAt = &at
	}
	if wire.Direction == "gateway_to_device" {
		at := wire.OccurredAt
		device.view.LastReceivedAt = &at
	}
	if wire.ReportIntervalSeconds > 0 {
		device.view.ReportIntervalSeconds = wire.ReportIntervalSeconds
	}
	if len(wire.TerminalParameters) > 0 {
		if device.view.TerminalParameters == nil {
			device.view.TerminalParameters = defaultTerminalParameters(device.view.ReportIntervalSeconds, device.view.GatewayHost, device.view.GatewayPort)
		}
		mergeTerminalParameters(device.view.TerminalParameters, wire.TerminalParameters)
		if intervalSeconds, ok := intParam(wire.TerminalParameters["interval_seconds"]); ok {
			device.view.ReportIntervalSeconds = intervalSeconds
		}
	}
	appendEventLocked(device, event)
	device.mu.Unlock()
	m.publish(event)
}

func (m *Manager) appendSystemEvent(id, summary, result, errText string) {
	device, err := m.lookup(id)
	if err != nil {
		return
	}
	event := Event{ID: m.eventSeq.Add(1), DeviceID: id, OccurredAt: time.Now().UTC(), Direction: "system", Protocol: "jtt808", Summary: summary, Result: result, Error: errText}
	device.mu.Lock()
	appendEventLocked(device, event)
	device.mu.Unlock()
	m.publish(event)
}

func (m *Manager) publish(event Event) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, ch := range m.subscribers {
		select {
		case ch <- event:
		default:
		}
	}
}

func (m *Manager) lookup(id string) (*Device, error) {
	m.mu.RLock()
	device := m.devices[id]
	m.mu.RUnlock()
	if device == nil {
		return nil, ErrNotFound
	}
	return device, nil
}

func snapshot(device *Device) DeviceView {
	device.mu.Lock()
	defer device.mu.Unlock()
	view := device.view
	view.TerminalParameters = copyTerminalParameters(device.view.TerminalParameters)
	view.Faults = copyBoolMap(device.view.Faults)
	view.MediaCapability.Channels = append([]MediaChannel(nil), device.view.MediaCapability.Channels...)
	view.EventCount = len(device.events)
	return view
}

func currentSessionAndPoint(device *Device, alarms []string) (wireSession, simulatorconfig.Point, error) {
	device.mu.Lock()
	defer device.mu.Unlock()
	if device.view.ConnectionStatus != "online" || device.session == nil {
		return nil, simulatorconfig.Point{}, fmt.Errorf("%w: device is not online", ErrConflict)
	}
	point := device.route[device.view.RouteIndex%len(device.route)]
	if device.view.RouteSource != "csv" || point.Ignition == nil {
		ignition := device.view.Ignition
		point.Ignition = &ignition
	}
	point.Alarms = append(append([]string(nil), point.Alarms...), alarms...)
	return device.session, point, nil
}

func (m *Manager) advanceRoute(device *Device, point simulatorconfig.Point) {
	device.mu.Lock()
	defer device.mu.Unlock()
	device.view.Latitude, device.view.Longitude, device.view.Speed = point.Latitude, point.Longitude, point.Speed
	device.view.RouteIndex = (device.view.RouteIndex + 1) % len(device.route)
	if device.session != nil {
		device.view.ReportIntervalSeconds = int(device.session.ReportInterval().Seconds())
		device.view.TerminalParameters = device.session.TerminalParameters()
	}
}

func (m *Manager) recordDeviceError(device *Device, id string, err error) {
	device.mu.Lock()
	device.view.LastError = err.Error()
	if device.reportCancel != nil {
		device.reportCancel()
		device.reportCancel = nil
	}
	device.view.ReportingStatus = "stopped"
	device.mu.Unlock()
	m.appendSystemEvent(id, "device operation failed", "failed", err.Error())
}

func appendEventLocked(device *Device, event Event) {
	device.events = append(device.events, event)
	if len(device.events) > maxEventsPerDevice {
		device.events = append([]Event(nil), device.events[len(device.events)-maxEventsPerDevice:]...)
	}
	device.view.EventCount = len(device.events)
}

func normalizeGenerateRequest(req GenerateRequest) GenerateRequest {
	if req.ReportIntervalSeconds == 0 {
		req.ReportIntervalSeconds = 5
	}
	if strings.TrimSpace(req.Scenario) == "" {
		req.Scenario = "normal"
	}
	return req
}

func validateGenerate(req GenerateRequest, scenarios map[string][]simulatorconfig.Point) error {
	if strings.TrimSpace(req.GatewayHost) == "" || strings.ContainsAny(req.GatewayHost, " \t\r\n") {
		return errors.New("gateway_host is required and cannot contain whitespace")
	}
	if req.GatewayPort <= 0 || req.GatewayPort > 65535 {
		return errors.New("gateway_port must be between 1 and 65535")
	}
	if req.Protocol != "jtt808" {
		return errors.New("v1.80 only supports jtt808")
	}
	if req.Count < 1 || req.Count > maxDevices {
		return fmt.Errorf("count must be between 1 and %d", maxDevices)
	}
	if len(req.IdentityStart) < 1 || len(req.IdentityStart) > 12 {
		return errors.New("identity_start must contain 1 to 12 digits")
	}
	if _, err := strconv.ParseUint(req.IdentityStart, 10, 64); err != nil {
		return errors.New("identity_start must contain digits only")
	}
	if req.ReportIntervalSeconds < 1 || req.ReportIntervalSeconds > 3600 {
		return errors.New("report_interval_seconds must be between 1 and 3600")
	}
	if _, ok := scenarios[req.Scenario]; !ok {
		return errors.New("unknown simulator scenario")
	}
	start, _ := strconv.ParseUint(req.IdentityStart, 10, 64)
	if len(strconv.FormatUint(start+uint64(req.Count-1), 10)) > 12 {
		return errors.New("generated identity exceeds 12 digits")
	}
	return nil
}

func reportDelay(device *Device) time.Duration {
	device.mu.Lock()
	defer device.mu.Unlock()
	if device.view.Scenario != "weak-network" {
		return 0
	}
	switch device.view.RouteIndex % 3 {
	case 1:
		return 800 * time.Millisecond
	case 2:
		return 1500 * time.Millisecond
	default:
		return 0
	}
}

func shouldAutoDisconnect(device *Device) bool {
	device.mu.Lock()
	defer device.mu.Unlock()
	return device.view.Scenario == "disconnect" && device.view.RouteIndex >= 1
}

func defaultRegistrationProfile(identity string) RegistrationProfile {
	profile, _ := normalizeRegistrationProfile(identity, RegistrationProfile{})
	return profile
}

func normalizeRegistrationProfile(identity string, profile RegistrationProfile) (RegistrationProfile, error) {
	if profile.ProtocolVersion == "" {
		profile.ProtocolVersion = "JT/T 808-2019"
	}
	if profile.ProtocolVersion != "JT/T 808-2019" {
		return RegistrationProfile{}, errors.New("only JT/T 808-2019 registration profile is supported")
	}
	if strings.TrimSpace(profile.ManufacturerID) == "" {
		profile.ManufacturerID = "OPENFMS"
	}
	if strings.TrimSpace(profile.TerminalModel) == "" {
		profile.TerminalModel = "OPENFMS-MDVR-SIM"
	}
	if strings.TrimSpace(profile.TerminalID) == "" {
		profile.TerminalID = identity
	}
	if profile.PlateColor == 0 {
		profile.PlateColor = 2
	}
	if strings.TrimSpace(profile.VehicleIdentifier) == "" {
		profile.VehicleIdentifier = "SIM-" + identity
	}
	if len([]byte(profile.ManufacturerID)) > 11 {
		return RegistrationProfile{}, errors.New("manufacturer_id must be at most 11 bytes")
	}
	if len([]byte(profile.TerminalModel)) > 30 {
		return RegistrationProfile{}, errors.New("terminal_model must be at most 30 bytes")
	}
	if len([]byte(profile.TerminalID)) > 30 {
		return RegistrationProfile{}, errors.New("terminal_id must be at most 30 bytes")
	}
	if len([]byte(profile.VehicleIdentifier)) > 64 {
		return RegistrationProfile{}, errors.New("vehicle_identifier must be at most 64 bytes")
	}
	return profile, nil
}

func isZeroRegistration(profile RegistrationProfile) bool {
	return profile.ProtocolVersion == "" && profile.ProvinceID == 0 && profile.CityID == 0 &&
		profile.ManufacturerID == "" && profile.TerminalModel == "" && profile.TerminalID == "" &&
		profile.PlateColor == 0 && profile.VehicleIdentifier == ""
}

func defaultTerminalParameters(reportIntervalSeconds int, serverIP string, serverPort int) map[string]any {
	return map[string]any{
		"heartbeat_interval": 20,
		"tcp_timeout":        defaultTCPTimeout,
		"server_ip":          serverIP,
		"server_port":        serverPort,
		"apn":                defaultAPN,
		"interval_seconds":   reportIntervalSeconds,
	}
}

func normalizeTerminalParameters(params map[string]any) (map[string]any, error) {
	result := make(map[string]any, len(params))
	for key, value := range params {
		switch key {
		case "heartbeat_interval", "tcp_timeout", "interval_seconds":
			integer, ok := intParam(value)
			if !ok || integer < 1 || integer > 3600 {
				return nil, fmt.Errorf("%s must be an integer between 1 and 3600", key)
			}
			result[key] = integer
		case "server_port":
			integer, ok := intParam(value)
			if !ok || integer < 1 || integer > 65535 {
				return nil, errors.New("server_port must be an integer between 1 and 65535")
			}
			result[key] = integer
		case "server_ip", "apn":
			text, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf("%s must be a string", key)
			}
			text = strings.TrimSpace(text)
			if text == "" || len([]byte(text)) > 128 {
				return nil, fmt.Errorf("%s must be 1 to 128 bytes", key)
			}
			result[key] = text
		default:
			return nil, fmt.Errorf("unsupported terminal parameter: %s", key)
		}
	}
	return result, nil
}

func intParam(value any) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case uint32:
		return int(v), true
	case float64:
		if v != float64(int(v)) {
			return 0, false
		}
		return int(v), true
	default:
		return 0, false
	}
}

func mergeTerminalParameters(target, source map[string]any) {
	for key, value := range source {
		target[key] = value
	}
}

func copyTerminalParameters(source map[string]any) map[string]any {
	result := make(map[string]any, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func copyBoolMap(source map[string]bool) map[string]bool {
	result := make(map[string]bool, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func defaultIgnitionForScenario(scenario string) bool {
	return scenario != "parked"
}

func defaultMediaCapability() MediaCapability {
	return MediaCapability{
		Protocol:     "JT/T 1078",
		GatewayPort:  1078,
		ChannelCount: 4,
		Channels: []MediaChannel{
			{ID: 1, Name: "CH1 前向", Status: "configured"},
			{ID: 2, Name: "CH2 车内", Status: "configured"},
			{ID: 3, Name: "CH3 左侧", Status: "configured"},
			{ID: 4, Name: "CH4 右侧", Status: "configured"},
		},
	}
}

func toWireRegistration(profile RegistrationProfile) jtt808.RegistrationOptions {
	return jtt808.RegistrationOptions{
		ProvinceID:        profile.ProvinceID,
		CityID:            profile.CityID,
		ManufacturerID:    profile.ManufacturerID,
		TerminalModel:     profile.TerminalModel,
		TerminalID:        profile.TerminalID,
		PlateColor:        profile.PlateColor,
		VehicleIdentifier: profile.VehicleIdentifier,
	}
}

func parseCSVRoute(name string, reader io.Reader) ([]simulatorconfig.Point, RouteSummary, error) {
	if strings.TrimSpace(name) == "" {
		name = "uploaded-route.csv"
	}
	csvReader := csv.NewReader(io.LimitReader(reader, 4<<20))
	csvReader.TrimLeadingSpace = true
	csvReader.FieldsPerRecord = -1
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, RouteSummary{}, fmt.Errorf("parse CSV route: %w", err)
	}
	if len(records) < 2 {
		return nil, RouteSummary{}, errors.New("CSV route requires a header and at least one data row")
	}
	header := csvHeaderIndex(records[0])
	latIndex, hasLat := header["latitude"]
	lngIndex, hasLng := header["longitude"]
	if !hasLat || !hasLng {
		return nil, RouteSummary{}, errors.New("CSV route requires latitude and longitude columns")
	}
	var route []simulatorconfig.Point
	invalidRows := 0
	var firstTimestamp, lastTimestamp string
	for rowIndex, record := range records[1:] {
		if len(route) >= 20000 {
			invalidRows += len(records) - rowIndex - 1
			break
		}
		lat, errLat := csvFloat(record, latIndex)
		lng, errLng := csvFloat(record, lngIndex)
		if errLat != nil || errLng != nil {
			invalidRows++
			continue
		}
		point := simulatorconfig.Point{Latitude: lat, Longitude: lng}
		if timestamp, ok := optionalCSVString(record, header, "timestamp"); ok {
			parsed, err := time.Parse(time.RFC3339, timestamp)
			if err != nil {
				invalidRows++
				continue
			}
			point.Timestamp = &parsed
			if firstTimestamp == "" {
				firstTimestamp = timestamp
			}
			lastTimestamp = timestamp
		}
		if value, ok := optionalCSVFloat(record, header, "speed"); ok {
			point.Speed = value
		}
		if value, ok := optionalCSVFloat(record, header, "heading"); ok {
			point.Heading = value
		}
		if value, ok := optionalCSVFloat(record, header, "altitude"); ok {
			point.Altitude = value
		}
		if value, ok := optionalCSVBool(record, header, "ignition"); ok {
			point.Ignition = &value
		}
		if value, ok := optionalCSVFloat(record, header, "odometer"); ok {
			point.Odometer = &value
		}
		if value, ok := optionalCSVFloat(record, header, "fuel_level"); ok {
			point.FuelLevel = &value
		}
		if value, ok := optionalCSVFloat(record, header, "temperature"); ok {
			point.Temperature = &value
		}
		if value, ok := optionalCSVInt(record, header, "satellites"); ok {
			point.Satellites = &value
		}
		route = append(route, point)
	}
	if len(route) == 0 {
		return nil, RouteSummary{}, errors.New("CSV route contains no valid points")
	}
	summary := summarizeRoute(name, "csv", route, invalidRows)
	summary.StartTime = firstTimestamp
	summary.EndTime = lastTimestamp
	if invalidRows > 0 {
		summary.Warnings = append(summary.Warnings, fmt.Sprintf("%d invalid CSV rows were skipped", invalidRows))
	}
	return route, summary, nil
}

func csvHeaderIndex(header []string) map[string]int {
	index := make(map[string]int, len(header))
	for i, name := range header {
		normalized := strings.ToLower(strings.TrimSpace(name))
		normalized = strings.ReplaceAll(normalized, " ", "_")
		index[normalized] = i
	}
	return index
}

func csvFloat(record []string, index int) (float64, error) {
	if index < 0 || index >= len(record) {
		return 0, errors.New("missing field")
	}
	return strconv.ParseFloat(strings.TrimSpace(record[index]), 64)
}

func optionalCSVString(record []string, header map[string]int, name string) (string, bool) {
	index, ok := header[name]
	if !ok || index >= len(record) {
		return "", false
	}
	value := strings.TrimSpace(record[index])
	return value, value != ""
}

func optionalCSVFloat(record []string, header map[string]int, name string) (float64, bool) {
	index, ok := header[name]
	if !ok {
		return 0, false
	}
	value, err := csvFloat(record, index)
	return value, err == nil
}

func optionalCSVInt(record []string, header map[string]int, name string) (int, bool) {
	index, ok := header[name]
	if !ok || index >= len(record) {
		return 0, false
	}
	value, err := strconv.Atoi(strings.TrimSpace(record[index]))
	return value, err == nil
}

func optionalCSVBool(record []string, header map[string]int, name string) (bool, bool) {
	value, ok := optionalCSVString(record, header, name)
	if !ok {
		return false, false
	}
	switch strings.ToLower(value) {
	case "1", "true", "yes", "on", "ignition":
		return true, true
	case "0", "false", "no", "off":
		return false, true
	default:
		return false, false
	}
}

func summarizeRoute(name, source string, route []simulatorconfig.Point, invalidRows int) RouteSummary {
	summary := RouteSummary{Name: name, Source: source, PointCount: len(route), InvalidRows: invalidRows}
	if len(route) == 0 {
		return summary
	}
	summary.MinLatitude, summary.MinLongitude, summary.MinSpeed = math.MaxFloat64, math.MaxFloat64, math.MaxFloat64
	summary.MaxLatitude, summary.MaxLongitude = -math.MaxFloat64, -math.MaxFloat64
	for _, point := range route {
		summary.MinLatitude = math.Min(summary.MinLatitude, point.Latitude)
		summary.MaxLatitude = math.Max(summary.MaxLatitude, point.Latitude)
		summary.MinLongitude = math.Min(summary.MinLongitude, point.Longitude)
		summary.MaxLongitude = math.Max(summary.MaxLongitude, point.Longitude)
		summary.MinSpeed = math.Min(summary.MinSpeed, point.Speed)
		summary.MaxSpeed = math.Max(summary.MaxSpeed, point.Speed)
	}
	return summary
}

func builtInScenarios() map[string][]simulatorconfig.Point {
	ignition := true
	off := false
	normal := []simulatorconfig.Point{
		{Latitude: 31.2085, Longitude: 121.4262, Speed: 0, Heading: 72, Altitude: 8, Ignition: &ignition},
		{Latitude: 31.2112, Longitude: 121.4348, Speed: 32, Heading: 83, Altitude: 8, Ignition: &ignition},
		{Latitude: 31.2149, Longitude: 121.4488, Speed: 64, Heading: 118, Altitude: 9, Ignition: &ignition},
		{Latitude: 31.2220, Longitude: 121.4593, Speed: 18, Heading: 160, Altitude: 10, Ignition: &ignition},
	}
	return map[string][]simulatorconfig.Point{
		"normal":        normal,
		"shanghai-loop": normal,
		"stationary":    {{Latitude: 31.230416, Longitude: 121.473701, Speed: 0, Heading: 0, Altitude: 6, Ignition: &ignition}},
		"unknown-device": {
			{Latitude: 31.1980, Longitude: 121.4100, Speed: 0, Heading: 45, Altitude: 7, Ignition: &ignition},
			{Latitude: 31.2005, Longitude: 121.4150, Speed: 28, Heading: 63, Altitude: 8, Ignition: &ignition},
		},
		"disconnect": {
			{Latitude: 31.2085, Longitude: 121.4262, Speed: 18, Heading: 72, Altitude: 8, Ignition: &ignition},
			{Latitude: 31.2092, Longitude: 121.4291, Speed: 22, Heading: 78, Altitude: 8, Ignition: &ignition},
		},
		"weak-network": {
			{Latitude: 31.2061, Longitude: 121.4250, Speed: 12, Heading: 70, Altitude: 8, Ignition: &ignition},
			{Latitude: 31.2090, Longitude: 121.4314, Speed: 28, Heading: 82, Altitude: 8, Ignition: &ignition},
			{Latitude: 31.2130, Longitude: 121.4420, Speed: 46, Heading: 105, Altitude: 9, Ignition: &ignition},
		},
		"parked": {{Latitude: 31.230416, Longitude: 121.473701, Speed: 0, Heading: 0, Altitude: 6, Ignition: &off}},
		"overspeed": {
			{Latitude: 31.2085, Longitude: 121.4262, Speed: 92, Heading: 72, Altitude: 8, Ignition: &ignition, Alarms: []string{"overspeed"}},
			{Latitude: 31.2165, Longitude: 121.4480, Speed: 108, Heading: 98, Altitude: 9, Ignition: &ignition, Alarms: []string{"overspeed"}},
			{Latitude: 31.2290, Longitude: 121.4680, Speed: 118, Heading: 130, Altitude: 10, Ignition: &ignition, Alarms: []string{"overspeed"}},
		},
		"sos": {
			{Latitude: 31.2085, Longitude: 121.4262, Speed: 0, Heading: 72, Altitude: 8, Ignition: &ignition, Alarms: []string{"sos"}},
			{Latitude: 31.2092, Longitude: 121.4278, Speed: 0, Heading: 72, Altitude: 8, Ignition: &ignition, Alarms: []string{"sos"}},
		},
	}
}

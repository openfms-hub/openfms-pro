package runtime

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
	"github.com/openfms-hub/open-fms/internal/simulator/jtt808client"
)

const (
	maxDevices         = 50
	maxEventsPerDevice = 250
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

type DeviceView struct {
	ID                    string     `json:"id"`
	Name                  string     `json:"name"`
	Protocol              string     `json:"protocol"`
	Identity              string     `json:"identity"`
	GatewayHost           string     `json:"gateway_host"`
	GatewayPort           int        `json:"gateway_port"`
	ConnectionStatus      string     `json:"connection_status"`
	ReportingStatus       string     `json:"reporting_status"`
	ReportIntervalSeconds int        `json:"report_interval_seconds"`
	Scenario              string     `json:"scenario"`
	RouteIndex            int        `json:"route_index"`
	Latitude              float64    `json:"latitude"`
	Longitude             float64    `json:"longitude"`
	Speed                 float64    `json:"speed"`
	LastSentAt            *time.Time `json:"last_sent_at,omitempty"`
	LastReceivedAt        *time.Time `json:"last_received_at,omitempty"`
	LastError             string     `json:"last_error,omitempty"`
	EventCount            int        `json:"event_count"`
}

type wireSession interface {
	Done() <-chan struct{}
	Close() error
	ReportInterval() time.Duration
	SendLocation(context.Context, simulatorconfig.Point) error
}

type dialSession func(context.Context, jtt808client.Options) (wireSession, error)

type Device struct {
	mu           sync.Mutex
	view         DeviceView
	route        []simulatorconfig.Point
	events       []Event
	session      wireSession
	reportCancel context.CancelFunc
}

type Manager struct {
	ctx           context.Context
	cancel        context.CancelFunc
	mu            sync.RWMutex
	devices       map[string]*Device
	order         []string
	subscribers   map[uint64]chan Event
	subscriberSeq uint64
	eventSeq      atomic.Uint64
	dial          dialSession
	scenarios     map[string][]simulatorconfig.Point
}

type Option func(*Manager)

func WithDialer(dial dialSession) Option { return func(m *Manager) { m.dial = dial } }

func NewManager(opts ...Option) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{
		ctx: ctx, cancel: cancel,
		devices:     make(map[string]*Device),
		subscribers: make(map[uint64]chan Event),
		scenarios:   builtInScenarios(),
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
		{ID: "shanghai-loop", Name: "上海城市路线", Description: "确定性城市道路位置序列", PointCount: len(m.scenarios["shanghai-loop"])},
		{ID: "stationary", Name: "静止设备", Description: "固定位置、速度为零", PointCount: 1},
		{ID: "unknown-device", Name: "未知设备", Description: "使用未建档身份验证治理链路", PointCount: len(m.scenarios["unknown-device"])},
	}
}

func (m *Manager) Generate(req GenerateRequest) ([]DeviceView, error) {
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
		device := &Device{view: DeviceView{
			ID: id, Name: fmt.Sprintf("模拟终端 %03d", i+1), Protocol: req.Protocol,
			Identity: identity, GatewayHost: req.GatewayHost, GatewayPort: req.GatewayPort,
			ConnectionStatus: "disconnected", ReportingStatus: "stopped",
			ReportIntervalSeconds: req.ReportIntervalSeconds, Scenario: req.Scenario,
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
	view := device.view
	device.mu.Unlock()
	m.appendSystemEvent(id, "connecting to gateway", "pending", "")
	session, err := m.dial(m.ctx, jtt808client.Options{
		Host: view.GatewayHost, Port: view.GatewayPort, Identity: view.Identity,
		ConnectTimeout: 5 * time.Second, AckTimeout: 3 * time.Second,
		ReportInterval: time.Duration(view.ReportIntervalSeconds) * time.Second,
		OnEvent:        func(event jtt808client.Event) { m.handleWireEvent(id, event) },
	})
	device.mu.Lock()
	if err != nil {
		device.view.ConnectionStatus = "error"
		device.view.LastError = err.Error()
		result := device.view
		device.mu.Unlock()
		m.appendSystemEvent(id, "gateway connection failed", "failed", err.Error())
		return result, err
	}
	device.session = session
	device.view.ConnectionStatus = "online"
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
	if device.reportCancel != nil {
		device.mu.Unlock()
		return DeviceView{}, fmt.Errorf("%w: reporting already started", ErrConflict)
	}
	ctx, cancel := context.WithCancel(m.ctx)
	device.reportCancel = cancel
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
		session, point, err := currentSessionAndPoint(device, nil)
		if err != nil {
			return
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
	device.view.ConnectionStatus = "disconnected"
	device.view.ReportingStatus = "stopped"
	device.mu.Unlock()
	m.appendSystemEvent(id, "gateway connection closed", "completed", "")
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
	point.Alarms = append([]string(nil), alarms...)
	return device.session, point, nil
}

func (m *Manager) advanceRoute(device *Device, point simulatorconfig.Point) {
	device.mu.Lock()
	defer device.mu.Unlock()
	device.view.Latitude, device.view.Longitude, device.view.Speed = point.Latitude, point.Longitude, point.Speed
	device.view.RouteIndex = (device.view.RouteIndex + 1) % len(device.route)
	device.view.ReportIntervalSeconds = int(device.session.ReportInterval().Seconds())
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

func builtInScenarios() map[string][]simulatorconfig.Point {
	ignition := true
	return map[string][]simulatorconfig.Point{
		"shanghai-loop": {
			{Latitude: 31.2085, Longitude: 121.4262, Speed: 0, Heading: 72, Altitude: 8, Ignition: &ignition},
			{Latitude: 31.2112, Longitude: 121.4348, Speed: 32, Heading: 83, Altitude: 8, Ignition: &ignition},
			{Latitude: 31.2149, Longitude: 121.4488, Speed: 64, Heading: 118, Altitude: 9, Ignition: &ignition},
			{Latitude: 31.2220, Longitude: 121.4593, Speed: 18, Heading: 160, Altitude: 10, Ignition: &ignition},
		},
		"stationary": {{Latitude: 31.230416, Longitude: 121.473701, Speed: 0, Heading: 0, Altitude: 6, Ignition: &ignition}},
		"unknown-device": {
			{Latitude: 31.1980, Longitude: 121.4100, Speed: 0, Heading: 45, Altitude: 7, Ignition: &ignition},
			{Latitude: 31.2005, Longitude: 121.4150, Speed: 28, Heading: 63, Altitude: 8, Ignition: &ignition},
		},
	}
}

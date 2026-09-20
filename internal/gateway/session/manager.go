package session

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

type statusPublisher interface {
	PublishDeviceStatus(ctx context.Context, deviceID string, online bool) error
}

type Manager struct {
	mu       sync.RWMutex
	sessions map[sessionKey]*protocol.DeviceSession
	statuses map[string]*identityStatus
	redis    statusPublisher
}

type sessionKey struct{ protocol, deviceID string }

type identityStatus struct {
	publishMu sync.Mutex
	version   uint64
	inFlight  int
}

func NewManager() *Manager {
	return &Manager{
		sessions: make(map[sessionKey]*protocol.DeviceSession),
		statuses: make(map[string]*identityStatus),
	}
}

func (m *Manager) WithRedis(rdb statusPublisher) *Manager {
	m.redis = rdb
	return m
}

func (m *Manager) Register(s *protocol.DeviceSession) error {
	if s == nil || s.Protocol == "" || s.DeviceID == "" {
		return fmt.Errorf("session protocol and device id are required")
	}
	key := sessionKey{s.Protocol, s.DeviceID}
	m.mu.Lock()
	existing := m.sessions[key]
	wasOnline := m.hasIdentityLocked(s.DeviceID)
	s.ConnectedAt = time.Now()
	s.LastSeen = time.Now()
	m.sessions[key] = s
	var status *identityStatus
	var version uint64
	if !wasOnline {
		status, version = m.beginStatusPublishLocked(s.DeviceID)
	}
	slog.Info("device registered", "device", s.DeviceID, "protocol", s.Protocol)
	m.mu.Unlock()
	if existing != nil {
		_ = existing.Conn.Close()
	}
	if !wasOnline {
		m.publishStatusIfCurrent(s.DeviceID, true, status, version)
	}
	return nil
}

func (m *Manager) Unregister(protocolName, deviceID string) {
	m.mu.Lock()
	last, version := false, uint64(0)
	var status *identityStatus
	if s, ok := m.sessions[sessionKey{protocolName, deviceID}]; ok {
		_ = s.Conn.Close()
		delete(m.sessions, sessionKey{protocolName, deviceID})
		last = !m.hasIdentityLocked(deviceID)
		if last {
			status, version = m.beginStatusPublishLocked(deviceID)
		}
	}
	m.mu.Unlock()
	if last {
		m.publishStatusIfCurrent(deviceID, false, status, version)
	}
}

func (m *Manager) UnregisterSession(s *protocol.DeviceSession) bool {
	if s == nil {
		return false
	}

	m.mu.Lock()
	key := sessionKey{s.Protocol, s.DeviceID}
	current, ok := m.sessions[key]
	if !ok || current != s {
		m.mu.Unlock()
		slog.Debug("stale device session ignored during unregister", "device", s.DeviceID)
		return false
	}
	delete(m.sessions, key)
	last := !m.hasIdentityLocked(s.DeviceID)
	var version uint64
	var status *identityStatus
	if last {
		status, version = m.beginStatusPublishLocked(s.DeviceID)
	}
	m.mu.Unlock()

	slog.Info("device unregistered", "device", s.DeviceID)
	if last {
		m.publishStatusIfCurrent(s.DeviceID, false, status, version)
	}
	return true
}

func (m *Manager) Get(protocolName, deviceID string) (*protocol.DeviceSession, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[sessionKey{protocolName, deviceID}]
	return s, ok
}

func (m *Manager) Touch(s *protocol.DeviceSession, at time.Time) {
	if s == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if current, ok := m.sessions[sessionKey{s.Protocol, s.DeviceID}]; ok && current == s && at.After(s.LastSeen) {
		s.LastSeen = at
	}
}

func (m *Manager) SendCommand(cmd protocol.Command) error {
	m.mu.RLock()
	var session *protocol.DeviceSession
	for key, candidate := range m.sessions {
		if key.deviceID == cmd.DeviceID {
			session = candidate
			break
		}
	}
	ok := session != nil
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("device not connected: %s", cmd.DeviceID)
	}
	_ = session
	return nil
}

func (m *Manager) OnlineCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.sessions)
}

func (m *Manager) OnlineDevices() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	unique := make(map[string]struct{})
	for key := range m.sessions {
		unique[key.deviceID] = struct{}{}
	}
	devices := make([]string, 0, len(unique))
	for id := range unique {
		devices = append(devices, id)
	}
	return devices
}

func (m *Manager) hasIdentityLocked(deviceID string) bool {
	for key := range m.sessions {
		if key.deviceID == deviceID {
			return true
		}
	}
	return false
}

func (m *Manager) beginStatusPublishLocked(deviceID string) (*identityStatus, uint64) {
	status := m.statuses[deviceID]
	if status == nil {
		status = &identityStatus{}
		m.statuses[deviceID] = status
	}
	status.version++
	status.inFlight++
	return status, status.version
}

func (m *Manager) publishStatusIfCurrent(deviceID string, online bool, status *identityStatus, version uint64) {
	status.publishMu.Lock()
	defer status.publishMu.Unlock()

	m.mu.RLock()
	currentStatus := m.statuses[deviceID]
	currentVersion := status.version
	currentOnline := m.hasIdentityLocked(deviceID)
	m.mu.RUnlock()
	if currentStatus == status && currentVersion == version && currentOnline == online {
		if online {
			m.SetOnline(deviceID)
		} else {
			m.SetOffline(deviceID)
		}
	}

	m.mu.Lock()
	status.inFlight--
	if m.statuses[deviceID] == status && status.inFlight == 0 && !m.hasIdentityLocked(deviceID) {
		delete(m.statuses, deviceID)
	}
	m.mu.Unlock()
}

func (m *Manager) SetOnline(deviceID string) {
	if m.redis == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := m.redis.PublishDeviceStatus(ctx, deviceID, true); err != nil {
		slog.Warn("failed to publish device online status", "device", deviceID, "err", err)
	}
}

func (m *Manager) SetOffline(deviceID string) {
	if m.redis == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := m.redis.PublishDeviceStatus(ctx, deviceID, false); err != nil {
		slog.Warn("failed to publish device offline status", "device", deviceID, "err", err)
	}
}

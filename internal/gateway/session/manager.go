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
	mu            sync.RWMutex
	sessions      map[sessionKey]*protocol.DeviceSession
	statusVersion map[string]uint64
	statusLocks   sync.Map
	redis         statusPublisher
}

type sessionKey struct{ protocol, deviceID string }

func NewManager() *Manager {
	return &Manager{
		sessions: make(map[sessionKey]*protocol.DeviceSession), statusVersion: make(map[string]uint64),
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
	var version uint64
	if !wasOnline {
		m.statusVersion[s.DeviceID]++
		version = m.statusVersion[s.DeviceID]
	}
	slog.Info("device registered", "device", s.DeviceID, "protocol", s.Protocol)
	m.mu.Unlock()
	if existing != nil {
		_ = existing.Conn.Close()
	}
	if !wasOnline {
		m.publishStatusIfCurrent(s.DeviceID, true, version)
	}
	return nil
}

func (m *Manager) Unregister(protocolName, deviceID string) {
	m.mu.Lock()
	last, version := false, uint64(0)
	if s, ok := m.sessions[sessionKey{protocolName, deviceID}]; ok {
		_ = s.Conn.Close()
		delete(m.sessions, sessionKey{protocolName, deviceID})
		last = !m.hasIdentityLocked(deviceID)
		if last {
			m.statusVersion[deviceID]++
			version = m.statusVersion[deviceID]
		}
	}
	m.mu.Unlock()
	if last {
		m.publishStatusIfCurrent(deviceID, false, version)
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
	if last {
		m.statusVersion[s.DeviceID]++
		version = m.statusVersion[s.DeviceID]
	}
	m.mu.Unlock()

	slog.Info("device unregistered", "device", s.DeviceID)
	if last {
		m.publishStatusIfCurrent(s.DeviceID, false, version)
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

func (m *Manager) publishStatusIfCurrent(deviceID string, online bool, version uint64) {
	value, _ := m.statusLocks.LoadOrStore(deviceID, &sync.Mutex{})
	lock := value.(*sync.Mutex)
	lock.Lock()
	defer lock.Unlock()
	m.mu.RLock()
	currentVersion := m.statusVersion[deviceID]
	currentOnline := m.hasIdentityLocked(deviceID)
	m.mu.RUnlock()
	if currentVersion != version || currentOnline != online {
		return
	}
	if online {
		m.SetOnline(deviceID)
	} else {
		m.SetOffline(deviceID)
	}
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

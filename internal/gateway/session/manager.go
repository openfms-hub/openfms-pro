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
	sessions map[string]*protocol.DeviceSession
	redis    statusPublisher
}

func NewManager() *Manager {
	return &Manager{
		sessions: make(map[string]*protocol.DeviceSession),
	}
}

func (m *Manager) WithRedis(rdb statusPublisher) *Manager {
	m.redis = rdb
	return m
}

func (m *Manager) Register(s *protocol.DeviceSession) error {
	m.mu.Lock()
	if existing, ok := m.sessions[s.DeviceID]; ok {
		slog.Warn("device already connected, replacing session", "device", s.DeviceID)
		existing.Conn.Close()
	}
	s.ConnectedAt = time.Now()
	s.LastSeen = time.Now()
	m.sessions[s.DeviceID] = s
	slog.Info("device registered", "device", s.DeviceID, "protocol", s.Protocol)
	m.mu.Unlock()

	m.SetOnline(s.DeviceID)
	return nil
}

func (m *Manager) Unregister(deviceID string) {
	m.mu.Lock()
	removed := false
	if s, ok := m.sessions[deviceID]; ok {
		s.Conn.Close()
		delete(m.sessions, deviceID)
		removed = true
		slog.Info("device unregistered", "device", deviceID)
	}
	m.mu.Unlock()
	if removed {
		m.SetOffline(deviceID)
	}
}

func (m *Manager) UnregisterSession(s *protocol.DeviceSession) bool {
	if s == nil {
		return false
	}

	m.mu.Lock()
	current, ok := m.sessions[s.DeviceID]
	if !ok || current != s {
		m.mu.Unlock()
		slog.Debug("stale device session ignored during unregister", "device", s.DeviceID)
		return false
	}
	delete(m.sessions, s.DeviceID)
	m.mu.Unlock()

	slog.Info("device unregistered", "device", s.DeviceID)
	m.SetOffline(s.DeviceID)
	return true
}

func (m *Manager) Get(deviceID string) (*protocol.DeviceSession, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[deviceID]
	return s, ok
}

func (m *Manager) Touch(s *protocol.DeviceSession, at time.Time) {
	if s == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if current, ok := m.sessions[s.DeviceID]; ok && current == s && at.After(s.LastSeen) {
		s.LastSeen = at
	}
}

func (m *Manager) SendCommand(cmd protocol.Command) error {
	m.mu.RLock()
	session, ok := m.sessions[cmd.DeviceID]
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
	devices := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		devices = append(devices, id)
	}
	return devices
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

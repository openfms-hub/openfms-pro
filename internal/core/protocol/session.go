package protocol

import (
	"net"
	"sync"
	"time"
)

// DeviceSession represents an authenticated device connection.
type DeviceSession struct {
	DeviceID      string
	IMEI          string
	Protocol      string
	Conn          net.Conn
	WriteMu       sync.Mutex
	ConnectedAt   time.Time
	LastSeen      time.Time
	Authenticated bool
}

// SessionManager tracks active device connections.
type SessionManager interface {
	Register(session *DeviceSession) error
	Unregister(protocolName, deviceID string)
	Get(protocolName, deviceID string) (*DeviceSession, bool)
	SendCommand(cmd Command) error
}

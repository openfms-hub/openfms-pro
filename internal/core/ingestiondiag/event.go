package ingestiondiag

import "time"

const Channel = "ingestion:diagnostics"

const (
	EventConnected        = "connected"
	EventDisconnected     = "disconnected"
	EventProtocolMessage  = "protocol_message"
	EventGatewayPublished = "gateway_published"
	EventTelemetryWritten = "telemetry_written"
	EventError            = "error"
)

// Event describes one observable stage of a device ingress connection.
// Raw protocol payloads and authentication material must not be included.
type Event struct {
	Version          int       `json:"version"`
	TenantHint       string    `json:"tenant_hint"`
	Event            string    `json:"event"`
	ConnectionID     string    `json:"connection_id,omitempty"`
	Protocol         string    `json:"protocol"`
	RemoteAddr       string    `json:"remote_addr,omitempty"`
	ProtocolDeviceID string    `json:"protocol_device_id,omitempty"`
	IdentityType     string    `json:"identity_type,omitempty"`
	MessageID        string    `json:"message_id,omitempty"`
	OccurredAt       time.Time `json:"occurred_at"`
	ErrorStage       string    `json:"error_stage,omitempty"`
	ErrorSummary     string    `json:"error_summary,omitempty"`
}

func (e *Event) ApplyDefaults() {
	if e.Version == 0 {
		e.Version = 1
	}
	if e.TenantHint == "" {
		e.TenantHint = "default"
	}
	if e.IdentityType == "" && e.ProtocolDeviceID != "" {
		e.IdentityType = "protocol_device_id"
	}
	if e.OccurredAt.IsZero() {
		e.OccurredAt = time.Now().UTC()
	}
	e.ConnectionID = truncate(e.ConnectionID, 64)
	e.Protocol = truncate(e.Protocol, 32)
	e.RemoteAddr = truncate(e.RemoteAddr, 255)
	e.ProtocolDeviceID = truncate(e.ProtocolDeviceID, 128)
	e.IdentityType = truncate(e.IdentityType, 32)
	e.MessageID = truncate(e.MessageID, 32)
	e.ErrorStage = truncate(e.ErrorStage, 64)
	e.ErrorSummary = truncate(e.ErrorSummary, 512)
}

func truncate(value string, limit int) string {
	if limit <= 0 {
		return value
	}
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

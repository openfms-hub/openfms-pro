package commandbus

import (
	"encoding/json"
	"time"
)

const (
	DispatchChannel = "command:dispatch"
	ResponseChannel = "command:responses"
)

type DispatchMessage struct {
	TenantID         string         `json:"tenant_id"`
	CommandID        string         `json:"command_id"`
	AttemptID        string         `json:"attempt_id"`
	AssetID          string         `json:"asset_id"`
	DeviceID         string         `json:"device_id"`
	Protocol         string         `json:"protocol"`
	ProtocolDeviceID string         `json:"protocol_device_id"`
	CommandType      string         `json:"command_type"`
	ProtocolCommand  string         `json:"protocol_command"`
	CorrelationID    string         `json:"correlation_id"`
	Params           map[string]any `json:"params"`
	CreatedAt        time.Time      `json:"created_at"`
}

func (m DispatchMessage) Marshal() ([]byte, error) {
	return json.Marshal(m)
}

func UnmarshalDispatch(raw string) (DispatchMessage, error) {
	var msg DispatchMessage
	err := json.Unmarshal([]byte(raw), &msg)
	return msg, err
}

type ResponseMessage struct {
	TenantID        string         `json:"tenant_id"`
	CommandID       string         `json:"command_id"`
	AttemptID       string         `json:"attempt_id,omitempty"`
	AssetID         string         `json:"asset_id,omitempty"`
	DeviceID        string         `json:"device_id"`
	Protocol        string         `json:"protocol"`
	CommandType     string         `json:"command_type"`
	ProtocolCommand string         `json:"protocol_command"`
	CorrelationID   string         `json:"correlation_id"`
	Status          string         `json:"status"`
	Success         bool           `json:"success"`
	ErrorMessage    string         `json:"error_message,omitempty"`
	Payload         map[string]any `json:"payload"`
	OccurredAt      time.Time      `json:"occurred_at"`
}

func (m ResponseMessage) Marshal() ([]byte, error) {
	return json.Marshal(m)
}

func UnmarshalResponse(raw string) (ResponseMessage, error) {
	var msg ResponseMessage
	err := json.Unmarshal([]byte(raw), &msg)
	return msg, err
}

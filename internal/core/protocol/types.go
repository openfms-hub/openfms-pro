package protocol

import "time"

// Frame is the raw decoded protocol message before normalization.
type Frame struct {
	MessageID  uint16
	SeqNum     uint16
	DeviceID   string
	Raw        []byte
	Payload    any
	ReceivedAt time.Time
}

// NormalizedTelemetry is the canonical telemetry event produced by every codec.
type NormalizedTelemetry struct {
	DeviceID         string
	Protocol         string
	ObservedDeviceID string
	Timestamp        time.Time
	Latitude         float64
	Longitude        float64
	Altitude         float64
	Speed            float64
	Heading          float64
	Satellites       int
	Accuracy         float64
	Ignition         bool
	Odometer         float64
	FuelLevel        *float64
	Temperature      *float64
	Alarms           []AlarmEvent
	SensorPayload    map[string]any
	Quality          map[string]any
	RawProtocol      string
	ReceivedAt       time.Time
}

// AlarmEvent is a normalized alert from the device.
type AlarmEvent struct {
	Type     AlarmType
	Severity AlarmSeverity
	Detail   string
}

type AlarmType int

const (
	AlarmSOS AlarmType = iota
	AlarmOverspeed
	AlarmGeofenceEnter
	AlarmGeofenceExit
	AlarmLowPower
	AlarmPowerOff
	AlarmVibration
	AlarmFatigueDriving
	AlarmPositioningFault
	AlarmCustom
)

type AlarmSeverity int

const (
	SeverityInfo AlarmSeverity = iota
	SeverityWarning
	SeverityCritical
)

// Command is a downstream command to send to a device.
type Command struct {
	DeviceID string
	Type     CommandType
	Params   map[string]any
}

type CommandType int

const (
	CmdSetParams CommandType = iota
	CmdQueryParams
	CmdReboot
	CmdPositionQuery
	CmdAlarmConfirm
	CmdStartLiveVideo
	CmdStopLiveVideo
)

// Ack is the acknowledgment from a device after a command.
type Ack struct {
	DeviceID  string
	SeqNum    uint16
	Success   bool
	ErrorCode uint16
	Detail    string
}

// NormalizedMediaPacket is a gateway-level media transport observation.
//
// It intentionally represents only the wire packet boundary. Media storage,
// transcoding, playback, evidence mapping, and product-level media events live
// outside the protocol gateway and must not be inferred from this type alone.
type NormalizedMediaPacket struct {
	DeviceID       string
	Protocol       string
	ChannelID      int
	Sequence       uint16
	DataType       int
	SubpackageType int
	Timestamp      uint64
	PayloadBytes   int
	ReceivedAt     time.Time
	Boundary       string
}

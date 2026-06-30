package protocol

import (
	"io"
	"net"
	"time"
)

// Codec handles encode/decode for a specific protocol.
// Every device protocol implements this interface; the gateway
// interacts with devices exclusively through it.
type Codec interface {
	// Name returns the protocol identifier, e.g. "jtt808".
	Name() string

	// Port returns the default TCP listen port.
	Port() int

	// Handshake reads the first message(s) to identify and authenticate
	// the device. Returns the device session or an error.
	Handshake(conn net.Conn) (*DeviceSession, error)

	// Decode reads one complete frame from the reader.
	// Framing (delimiter/length-prefix) is handled internally.
	Decode(reader io.Reader) (*Frame, error)

	// Encode serializes a command into wire format for sending to a device.
	Encode(cmd Command) ([]byte, error)

	// Normalize converts a decoded frame into a normalized type.
	// Not all frames are telemetry — the return is a union the gateway type-switches on.
	Normalize(frame *Frame) (any, error)

	// EncodeAck encodes a protocol-specific acknowledgment for a received frame.
	EncodeAck(frame *Frame) ([]byte, error)

	// HeartbeatInterval returns the expected heartbeat period.
	HeartbeatInterval() time.Duration
}

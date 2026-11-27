package teltonikafmb

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"log"
	"net"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

const (
	portTeltonika = 8201
	heartbeatSecs = 300

	codecIDLegacy   = 0x08
	codecIDExtended = 0x8E

	// Common Teltonika IO element IDs.
	ioIgnition    = 0x00EF // Digital input 1 is often ignition on FMB devices
	ioOdometer    = 0x00C7 // Total odometer
	ioFuel        = 0x0017 // Fuel level percentage
	ioTemperature = 0x006F // External temperature
)

func init() {
	protocol.Register(&Codec{})
}

// Codec implements protocol.Codec for Teltonika FMB series.
type Codec struct{}

func (c *Codec) Name() string                     { return "teltonika-fmb" }
func (c *Codec) Port() int                        { return portTeltonika }
func (c *Codec) HeartbeatInterval() time.Duration { return heartbeatSecs * time.Second }

// Handshake reads the IMEI preamble (15-byte IMEI prefixed with 2-byte length).
// Server responds with 0x01 to accept, 0x00 to reject.
func (c *Codec) Handshake(conn net.Conn) (*protocol.DeviceSession, error) {
	var lenBuf [2]byte
	if _, err := io.ReadFull(conn, lenBuf[:]); err != nil {
		return nil, fmt.Errorf("read IMEI length: %w", err)
	}
	imeiLen := int(binary.BigEndian.Uint16(lenBuf[:]))
	if imeiLen == 0 || imeiLen > 32 {
		return nil, fmt.Errorf("invalid IMEI length: %d", imeiLen)
	}
	imeiBuf := make([]byte, imeiLen)
	if _, err := io.ReadFull(conn, imeiBuf); err != nil {
		return nil, fmt.Errorf("read IMEI: %w", err)
	}
	imei := string(imeiBuf)

	if _, err := conn.Write([]byte{0x01}); err != nil {
		return nil, fmt.Errorf("write accept: %w", err)
	}

	return &protocol.DeviceSession{
		DeviceID:      imei,
		IMEI:          imei,
		Protocol:      c.Name(),
		Conn:          conn,
		ConnectedAt:   time.Now(),
		LastSeen:      time.Now(),
		Authenticated: true,
	}, nil
}

// Decode reads one Teltonika AVL data packet.
// Framing: 4-byte zero prefix + 4-byte data length + data + 4-byte CRC-32.
func (c *Codec) Decode(reader io.Reader) (*protocol.Frame, error) {
	var prefix [4]byte
	if _, err := io.ReadFull(reader, prefix[:]); err != nil {
		return nil, fmt.Errorf("read zero prefix: %w", err)
	}
	if prefix != ([4]byte{}) {
		log.Printf("teltonika-fmb: non-zero prefix % x", prefix[:])
	}

	var lenBuf [4]byte
	if _, err := io.ReadFull(reader, lenBuf[:]); err != nil {
		return nil, fmt.Errorf("read data length: %w", err)
	}
	dataLen := binary.BigEndian.Uint32(lenBuf[:])
	if dataLen == 0 || dataLen > 10*1024*1024 {
		return nil, fmt.Errorf("invalid data length: %d", dataLen)
	}

	data := make([]byte, dataLen)
	if _, err := io.ReadFull(reader, data); err != nil {
		return nil, fmt.Errorf("read data field: %w", err)
	}

	var crcBuf [4]byte
	if _, err := io.ReadFull(reader, crcBuf[:]); err != nil {
		return nil, fmt.Errorf("read CRC-32: %w", err)
	}
	receivedCRC := binary.BigEndian.Uint32(crcBuf[:])

	computedCRC := crc32.ChecksumIEEE(data)
	if receivedCRC != computedCRC {
		return nil, fmt.Errorf("CRC-32 mismatch: received 0x%08X, computed 0x%08X", receivedCRC, computedCRC)
	}

	return &protocol.Frame{
		MessageID:  uint16(data[0]),
		Raw:        data,
		ReceivedAt: time.Now(),
	}, nil
}

// Encode serializes a downstream command into Teltonika FMB wire format.
// Teltonika FMB server-to-device commands use a GPRS text command framing:
// 4-byte zero prefix + 4-byte length + command bytes + 4-byte CRC-32.
func (c *Codec) Encode(cmd protocol.Command) ([]byte, error) {
	var text string
	switch cmd.Type {
	case protocol.CmdSetParams:
		text = fmt.Sprintf("setparam %v", cmd.Params)
	case protocol.CmdQueryParams:
		text = "getparams"
	case protocol.CmdReboot:
		text = "reboot"
	case protocol.CmdPositionQuery:
		text = "getgps"
	case protocol.CmdAlarmConfirm:
		return nil, fmt.Errorf("teltonika-fmb: alarm confirm not supported")
	default:
		return nil, fmt.Errorf("teltonika-fmb: unsupported command type: %d", cmd.Type)
	}

	data := []byte(text)
	var buf bytes.Buffer
	var zeros [4]byte
	buf.Write(zeros[:])
	binary.Write(&buf, binary.BigEndian, uint32(len(data)))
	buf.Write(data)
	binary.Write(&buf, binary.BigEndian, crc32.ChecksumIEEE(data))
	return buf.Bytes(), nil
}

// Normalize parses the AVL data field stored in frame.Raw into a slice of
// NormalizedTelemetry, since one packet can contain multiple records.
func (c *Codec) Normalize(frame *protocol.Frame) (any, error) {
	data := frame.Raw
	if len(data) < 2 {
		return nil, fmt.Errorf("data field too short: %d bytes", len(data))
	}

	codecID := data[0]
	switch codecID {
	case codecIDLegacy, codecIDExtended:
	default:
		return nil, fmt.Errorf("unsupported codec ID: 0x%02X", codecID)
	}

	r := bytes.NewReader(data)
	if _, err := r.ReadByte(); err != nil { // codec ID
		return nil, err
	}

	recordCount, err := r.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("read record count: %w", err)
	}

	telemetry := make([]protocol.NormalizedTelemetry, 0, recordCount)
	for i := 0; i < int(recordCount); i++ {
		t, err := parseAVLRecord(r, frame.DeviceID, codecID)
		if err != nil {
			return nil, fmt.Errorf("parse record %d: %w", i, err)
		}
		telemetry = append(telemetry, t)
	}

	trailerCount, err := r.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("read trailing record count: %w", err)
	}
	if int(trailerCount) != len(telemetry) {
		return nil, fmt.Errorf("record count mismatch: header %d, trailer %d", len(telemetry), trailerCount)
	}

	return telemetry, nil
}

// EncodeAck returns a 4-byte big-endian record count acknowledging accepted records.
func (c *Codec) EncodeAck(frame *protocol.Frame) ([]byte, error) {
	count := uint32(1)
	if frame != nil && frame.Payload != nil {
		if ts, ok := frame.Payload.([]protocol.NormalizedTelemetry); ok {
			count = uint32(len(ts))
		}
	}
	ack := make([]byte, 4)
	binary.BigEndian.PutUint32(ack, count)
	return ack, nil
}

// --- AVL record parsing ---

func parseAVLRecord(r *bytes.Reader, deviceID string, codecID byte) (protocol.NormalizedTelemetry, error) {
	var ts int64
	if err := binary.Read(r, binary.BigEndian, &ts); err != nil {
		return protocol.NormalizedTelemetry{}, fmt.Errorf("read timestamp: %w", err)
	}

	priority, err := r.ReadByte()
	if err != nil {
		return protocol.NormalizedTelemetry{}, fmt.Errorf("read priority: %w", err)
	}

	var lon, lat int32
	var altitude int16
	var angle int16
	var satellites byte
	var speed int16

	if err := binary.Read(r, binary.BigEndian, &lon); err != nil {
		return protocol.NormalizedTelemetry{}, fmt.Errorf("read longitude: %w", err)
	}
	if err := binary.Read(r, binary.BigEndian, &lat); err != nil {
		return protocol.NormalizedTelemetry{}, fmt.Errorf("read latitude: %w", err)
	}
	if err := binary.Read(r, binary.BigEndian, &altitude); err != nil {
		return protocol.NormalizedTelemetry{}, fmt.Errorf("read altitude: %w", err)
	}
	if err := binary.Read(r, binary.BigEndian, &angle); err != nil {
		return protocol.NormalizedTelemetry{}, fmt.Errorf("read angle: %w", err)
	}
	if satellites, err = r.ReadByte(); err != nil {
		return protocol.NormalizedTelemetry{}, fmt.Errorf("read satellites: %w", err)
	}
	if err := binary.Read(r, binary.BigEndian, &speed); err != nil {
		return protocol.NormalizedTelemetry{}, fmt.Errorf("read speed: %w", err)
	}

	ioValues, eventID, err := parseIOElements(r, codecID)
	if err != nil {
		return protocol.NormalizedTelemetry{}, fmt.Errorf("parse IO elements: %w", err)
	}

	t := protocol.NormalizedTelemetry{
		DeviceID:    deviceID,
		Timestamp:   time.UnixMilli(ts).UTC(),
		Latitude:    float64(lat) / 1e7,
		Longitude:   float64(lon) / 1e7,
		Altitude:    float64(altitude),
		Speed:       float64(speed),
		Heading:     float64(angle),
		Satellites:  int(satellites),
		RawProtocol: "teltonika-fmb",
		ReceivedAt:  time.Now(),
	}

	applyIOValues(&t, ioValues, eventID, priority)

	return t, nil
}

// parseIOElements reads the variable-length IO section for one record.
// Codec 0x08 uses 1-byte counts; Codec 0x8E uses 2-byte counts.
func parseIOElements(r *bytes.Reader, codecID byte) (map[uint16]uint64, uint16, error) {
	var eventID uint16
	if err := binary.Read(r, binary.BigEndian, &eventID); err != nil {
		return nil, 0, fmt.Errorf("read event IO ID: %w", err)
	}

	values := make(map[uint16]uint64)

	countSize := 1
	if codecID == codecIDExtended {
		countSize = 2
	}

	for _, elemSize := range []int{1, 2, 4, 8} {
		n, err := readCount(r, countSize)
		if err != nil {
			return nil, 0, fmt.Errorf("read IO count (size %d): %w", elemSize, err)
		}
		for i := 0; i < n; i++ {
			var id uint16
			if err := binary.Read(r, binary.BigEndian, &id); err != nil {
				return nil, 0, fmt.Errorf("read IO ID: %w", err)
			}
			val, err := readIOValue(r, elemSize)
			if err != nil {
				return nil, 0, fmt.Errorf("read IO value (id %d, size %d): %w", id, elemSize, err)
			}
			values[id] = val
		}
	}

	return values, eventID, nil
}

func readCount(r *bytes.Reader, size int) (int, error) {
	if size == 1 {
		b, err := r.ReadByte()
		return int(b), err
	}
	var v uint16
	if err := binary.Read(r, binary.BigEndian, &v); err != nil {
		return 0, err
	}
	return int(v), nil
}

func readIOValue(r *bytes.Reader, size int) (uint64, error) {
	switch size {
	case 1:
		b, err := r.ReadByte()
		return uint64(b), err
	case 2:
		var v uint16
		err := binary.Read(r, binary.BigEndian, &v)
		return uint64(v), err
	case 4:
		var v uint32
		err := binary.Read(r, binary.BigEndian, &v)
		return uint64(v), err
	case 8:
		var v uint64
		err := binary.Read(r, binary.BigEndian, &v)
		return v, err
	default:
		return 0, fmt.Errorf("unsupported IO value size: %d", size)
	}
}

func applyIOValues(t *protocol.NormalizedTelemetry, values map[uint16]uint64, eventID uint16, priority byte) {
	if v, ok := values[ioIgnition]; ok {
		t.Ignition = v != 0
	}
	if v, ok := values[ioOdometer]; ok {
		t.Odometer = float64(v)
	}
	if v, ok := values[ioFuel]; ok {
		fuel := float64(v)
		t.FuelLevel = &fuel
	}
	if v, ok := values[ioTemperature]; ok {
		temp := float64(int64(v))
		t.Temperature = &temp
	}

	if priority == 2 {
		t.Alarms = append(t.Alarms, protocol.AlarmEvent{
			Type:     protocol.AlarmSOS,
			Severity: protocol.SeverityCritical,
			Detail:   fmt.Sprintf("panic event IO ID 0x%04X", eventID),
		})
	}
}

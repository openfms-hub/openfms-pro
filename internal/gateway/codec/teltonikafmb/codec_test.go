package teltonikafmb

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"net"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

// --- test helpers ---

// buildAVLDataField builds the data field (everything between the length
// prefix and the CRC) for a given codec ID and set of raw records.
func buildAVLDataField(codecID byte, records [][]byte) []byte {
	var buf bytes.Buffer
	buf.WriteByte(codecID)
	buf.WriteByte(byte(len(records)))
	for _, rec := range records {
		buf.Write(rec)
	}
	buf.WriteByte(byte(len(records)))
	return buf.Bytes()
}

// buildAVLRecord constructs a single Codec 0x08/0x8E AVL record with the
// given GPS fields and a minimal IO section (event ID + four zero counts).
func buildAVLRecord(ts int64, priority byte, lon, lat int32, alt, angle int16, sats byte, speed int16, ioSection []byte) []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.BigEndian, ts)
	buf.WriteByte(priority)
	binary.Write(&buf, binary.BigEndian, lon)
	binary.Write(&buf, binary.BigEndian, lat)
	binary.Write(&buf, binary.BigEndian, alt)
	binary.Write(&buf, binary.BigEndian, angle)
	buf.WriteByte(sats)
	binary.Write(&buf, binary.BigEndian, speed)
	if ioSection == nil {
		// minimal IO: event ID 0, all counts zero
		binary.Write(&buf, binary.BigEndian, uint16(0))
		buf.WriteByte(0) // N1
		buf.WriteByte(0) // N2
		buf.WriteByte(0) // N4
		buf.WriteByte(0) // N8
	} else {
		buf.Write(ioSection)
	}
	return buf.Bytes()
}

// buildIOSection builds an IO section with 1-byte counts (codec 0x08 style).
func buildIOSection08(eventID uint16, oneByte, twoByte, fourByte, eightByte map[uint16][]byte) []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.BigEndian, eventID)

	buf.WriteByte(byte(len(oneByte)))
	for id, val := range oneByte {
		binary.Write(&buf, binary.BigEndian, id)
		buf.Write(val)
	}

	buf.WriteByte(byte(len(twoByte)))
	for id, val := range twoByte {
		binary.Write(&buf, binary.BigEndian, id)
		buf.Write(val)
	}

	buf.WriteByte(byte(len(fourByte)))
	for id, val := range fourByte {
		binary.Write(&buf, binary.BigEndian, id)
		buf.Write(val)
	}

	buf.WriteByte(byte(len(eightByte)))
	for id, val := range eightByte {
		binary.Write(&buf, binary.BigEndian, id)
		buf.Write(val)
	}

	return buf.Bytes()
}

// buildIOSection16 builds an IO section with 2-byte counts (codec 0x8E style).
func buildIOSection16(eventID uint16, oneByte, twoByte, fourByte, eightByte map[uint16][]byte) []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.BigEndian, eventID)

	binary.Write(&buf, binary.BigEndian, uint16(len(oneByte)))
	for id, val := range oneByte {
		binary.Write(&buf, binary.BigEndian, id)
		buf.Write(val)
	}

	binary.Write(&buf, binary.BigEndian, uint16(len(twoByte)))
	for id, val := range twoByte {
		binary.Write(&buf, binary.BigEndian, id)
		buf.Write(val)
	}

	binary.Write(&buf, binary.BigEndian, uint16(len(fourByte)))
	for id, val := range fourByte {
		binary.Write(&buf, binary.BigEndian, id)
		buf.Write(val)
	}

	binary.Write(&buf, binary.BigEndian, uint16(len(eightByte)))
	for id, val := range eightByte {
		binary.Write(&buf, binary.BigEndian, id)
		buf.Write(val)
	}

	return buf.Bytes()
}

// wrapPacket wraps a data field with the 4-byte zero prefix, 4-byte length,
// and 4-byte CRC-32.
func wrapPacket(data []byte) []byte {
	var buf bytes.Buffer
	buf.Write(make([]byte, 4)) // zero prefix
	binary.Write(&buf, binary.BigEndian, uint32(len(data)))
	buf.Write(data)
	binary.Write(&buf, binary.BigEndian, crc32.ChecksumIEEE(data))
	return buf.Bytes()
}

// --- tests ---

func TestCodecNamePort(t *testing.T) {
	c := &Codec{}
	if c.Name() != "teltonika-fmb" {
		t.Fatalf("name: got %s, want teltonika-fmb", c.Name())
	}
	if c.Port() != 8201 {
		t.Fatalf("port: got %d, want 8201", c.Port())
	}
	if c.HeartbeatInterval() != 300*time.Second {
		t.Fatalf("heartbeat: got %v, want 300s", c.HeartbeatInterval())
	}
}

func TestEncodeAck(t *testing.T) {
	c := &Codec{}

	// Default: 1 record
	ack, err := c.EncodeAck(&protocol.Frame{})
	if err != nil {
		t.Fatalf("EncodeAck error: %v", err)
	}
	if len(ack) != 4 {
		t.Fatalf("ack length: got %d, want 4", len(ack))
	}
	if binary.BigEndian.Uint32(ack) != 1 {
		t.Fatalf("ack value: got %d, want 1", binary.BigEndian.Uint32(ack))
	}

	// With payload telemetry slice: count matches
	ts := []protocol.NormalizedTelemetry{{}, {}, {}}
	ack2, _ := c.EncodeAck(&protocol.Frame{Payload: ts})
	if binary.BigEndian.Uint32(ack2) != 3 {
		t.Fatalf("ack value with payload: got %d, want 3", binary.BigEndian.Uint32(ack2))
	}
}

func TestDecodeAndNormalize_SingleRecord(t *testing.T) {
	c := &Codec{}

	// Known values
	ts := int64(1719500000000) // 2024-06-27 ~13:46 UTC
	priority := byte(1)
	lon := int32(1214736700) // 121.47367 deg
	lat := int32(312389000)  // 31.2389 deg
	alt := int16(50)
	angle := int16(180)
	sats := byte(8)
	speed := int16(65)

	rec := buildAVLRecord(ts, priority, lon, lat, alt, angle, sats, speed, nil)
	dataField := buildAVLDataField(codecIDLegacy, [][]byte{rec})
	packet := wrapPacket(dataField)

	frame, err := c.Decode(bytes.NewReader(packet))
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	if frame.MessageID != codecIDLegacy {
		t.Fatalf("MessageID: got 0x%02X, want 0x%02X", frame.MessageID, codecIDLegacy)
	}
	if !bytes.Equal(frame.Raw, dataField) {
		t.Fatalf("Raw mismatch: got % x, want % x", frame.Raw, dataField)
	}

	result, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	telem, ok := result.([]protocol.NormalizedTelemetry)
	if !ok {
		t.Fatalf("Normalize returned %T, want []NormalizedTelemetry", result)
	}
	if len(telem) != 1 {
		t.Fatalf("telemetry count: got %d, want 1", len(telem))
	}

	tel := telem[0]
	expectedTS := time.UnixMilli(ts).UTC()
	if !tel.Timestamp.Equal(expectedTS) {
		t.Fatalf("timestamp: got %v, want %v", tel.Timestamp, expectedTS)
	}
	if tel.Longitude != 121.47367 {
		t.Fatalf("longitude: got %f, want 121.47367", tel.Longitude)
	}
	if tel.Latitude != 31.2389 {
		t.Fatalf("latitude: got %f, want 31.2389", tel.Latitude)
	}
	if tel.Altitude != 50 {
		t.Fatalf("altitude: got %f, want 50", tel.Altitude)
	}
	if tel.Heading != 180 {
		t.Fatalf("heading: got %f, want 180", tel.Heading)
	}
	if tel.Satellites != 8 {
		t.Fatalf("satellites: got %d, want 8", tel.Satellites)
	}
	if tel.Speed != 65 {
		t.Fatalf("speed: got %f, want 65", tel.Speed)
	}
	if tel.RawProtocol != "teltonika-fmb" {
		t.Fatalf("RawProtocol: got %s, want teltonika-fmb", tel.RawProtocol)
	}
}

func TestDecode_CRCValid(t *testing.T) {
	c := &Codec{}
	rec := buildAVLRecord(1719500000000, 1, 1214736700, 31238900, 50, 180, 8, 65, nil)
	dataField := buildAVLDataField(codecIDLegacy, [][]byte{rec})
	packet := wrapPacket(dataField)

	_, err := c.Decode(bytes.NewReader(packet))
	if err != nil {
		t.Fatalf("Decode with valid CRC failed: %v", err)
	}
}

func TestDecode_CRCInvalid(t *testing.T) {
	c := &Codec{}
	rec := buildAVLRecord(1719500000000, 1, 1214736700, 31238900, 50, 180, 8, 65, nil)
	dataField := buildAVLDataField(codecIDLegacy, [][]byte{rec})

	// Build packet with wrong CRC
	var buf bytes.Buffer
	buf.Write(make([]byte, 4))
	binary.Write(&buf, binary.BigEndian, uint32(len(dataField)))
	buf.Write(dataField)
	binary.Write(&buf, binary.BigEndian, uint32(0xDEADBEEF)) // wrong CRC

	_, err := c.Decode(bytes.NewReader(buf.Bytes()))
	if err == nil {
		t.Fatal("expected CRC mismatch error, got nil")
	}
}

func TestDecodeAndNormalize_MultipleRecords(t *testing.T) {
	c := &Codec{}

	rec1 := buildAVLRecord(1719500000000, 1, 1214736700, 312389000, 50, 180, 8, 65, nil)
	rec2 := buildAVLRecord(1719500060000, 1, 1214736800, 312390000, 55, 190, 9, 70, nil)
	rec3 := buildAVLRecord(1719500120000, 1, 1214736900, 312391000, 60, 200, 10, 75, nil)

	dataField := buildAVLDataField(codecIDLegacy, [][]byte{rec1, rec2, rec3})
	packet := wrapPacket(dataField)

	frame, err := c.Decode(bytes.NewReader(packet))
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}

	result, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	telem := result.([]protocol.NormalizedTelemetry)
	if len(telem) != 3 {
		t.Fatalf("telemetry count: got %d, want 3", len(telem))
	}

	// Verify second record details
	if telem[1].Longitude != 121.47368 {
		t.Fatalf("rec2 longitude: got %f, want 121.47368", telem[1].Longitude)
	}
	if telem[1].Latitude != 31.239 {
		t.Fatalf("rec2 latitude: got %f, want 31.239", telem[1].Latitude)
	}
	if telem[1].Speed != 70 {
		t.Fatalf("rec2 speed: got %f, want 70", telem[1].Speed)
	}
	if !telem[2].Timestamp.Equal(time.UnixMilli(1719500120000).UTC()) {
		t.Fatalf("rec3 timestamp: got %v", telem[2].Timestamp)
	}

	// Ack should reflect 3 records
	ack, _ := c.EncodeAck(&protocol.Frame{Payload: telem})
	if binary.BigEndian.Uint32(ack) != 3 {
		t.Fatalf("ack: got %d, want 3", binary.BigEndian.Uint32(ack))
	}
}

func TestDecodeAndNormalize_Codec8E(t *testing.T) {
	c := &Codec{}

	ts := int64(1719500000000)
	priority := byte(1)
	lon := int32(-739900000) // -73.99 deg (negative = West)
	lat := int32(407500000)  // 40.75 deg
	alt := int16(10)
	angle := int16(45)
	sats := byte(7)
	speed := int16(30)

	ioSection := buildIOSection16(
		0x0001,                                // event IO ID
		map[uint16][]byte{ioIgnition: {0x01}}, // ignition on
		map[uint16][]byte{},
		map[uint16][]byte{ioOdometer: {0x00, 0x01, 0x86, 0xA0}},                     // 99900 m
		map[uint16][]byte{ioFuel: {0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x4B}}, // 75
	)

	rec := buildAVLRecord(ts, priority, lon, lat, alt, angle, sats, speed, ioSection)
	dataField := buildAVLDataField(codecIDExtended, [][]byte{rec})
	packet := wrapPacket(dataField)

	frame, err := c.Decode(bytes.NewReader(packet))
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	if frame.MessageID != codecIDExtended {
		t.Fatalf("MessageID: got 0x%02X, want 0x%02X", frame.MessageID, codecIDExtended)
	}

	result, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	telem := result.([]protocol.NormalizedTelemetry)
	if len(telem) != 1 {
		t.Fatalf("telemetry count: got %d, want 1", len(telem))
	}

	tel := telem[0]
	if tel.Longitude != -73.99 {
		t.Fatalf("longitude: got %f, want -73.99", tel.Longitude)
	}
	if tel.Latitude != 40.75 {
		t.Fatalf("latitude: got %f, want 40.75", tel.Latitude)
	}
	if !tel.Ignition {
		t.Fatal("ignition: got false, want true")
	}
	if tel.Odometer != 100000 {
		t.Fatalf("odometer: got %f, want 100000", tel.Odometer)
	}
	if tel.FuelLevel == nil || *tel.FuelLevel != 75 {
		t.Fatalf("fuel level: got %v, want 75", tel.FuelLevel)
	}
}

func TestDecodeAndNormalize_IOElements_08(t *testing.T) {
	c := &Codec{}

	ts := int64(1719500000000)
	ioSection := buildIOSection08(
		0x0005,
		map[uint16][]byte{ioIgnition: {0x01}},
		map[uint16][]byte{},
		map[uint16][]byte{ioOdometer: {0x00, 0x01, 0x86, 0xA0}},
		map[uint16][]byte{},
	)

	rec := buildAVLRecord(ts, 1, 1214736700, 31238900, 50, 180, 8, 65, ioSection)
	dataField := buildAVLDataField(codecIDLegacy, [][]byte{rec})
	packet := wrapPacket(dataField)

	frame, _ := c.Decode(bytes.NewReader(packet))
	result, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	telem := result.([]protocol.NormalizedTelemetry)
	tel := telem[0]

	if !tel.Ignition {
		t.Fatal("ignition: got false, want true")
	}
	if tel.Odometer != 100000 {
		t.Fatalf("odometer: got %f, want 100000", tel.Odometer)
	}
}

func TestDecodeAndNormalize_PanicPriority(t *testing.T) {
	c := &Codec{}

	rec := buildAVLRecord(1719500000000, 2, 1214736700, 31238900, 50, 180, 8, 65, nil)
	dataField := buildAVLDataField(codecIDLegacy, [][]byte{rec})
	packet := wrapPacket(dataField)

	frame, _ := c.Decode(bytes.NewReader(packet))
	result, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	telem := result.([]protocol.NormalizedTelemetry)
	if len(telem[0].Alarms) != 1 {
		t.Fatalf("alarms: got %d, want 1", len(telem[0].Alarms))
	}
	if telem[0].Alarms[0].Type != protocol.AlarmSOS {
		t.Fatalf("alarm type: got %d, want AlarmSOS", telem[0].Alarms[0].Type)
	}
	if telem[0].Alarms[0].Severity != protocol.SeverityCritical {
		t.Fatalf("alarm severity: got %d, want SeverityCritical", telem[0].Alarms[0].Severity)
	}
}

func TestDecode_UnsupportedCodecID(t *testing.T) {
	c := &Codec{}

	// Build a data field with an unsupported codec ID (0x07)
	dataField := []byte{0x07, 0x01, 0x00, 0x00, 0x00, 0x01}
	packet := wrapPacket(dataField)

	frame, err := c.Decode(bytes.NewReader(packet))
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}

	_, err = c.Normalize(frame)
	if err == nil {
		t.Fatal("expected error for unsupported codec ID, got nil")
	}
}

func TestDecode_TruncatedPacket(t *testing.T) {
	c := &Codec{}

	// Only 2 bytes of zero prefix - should fail reading
	_, err := c.Decode(bytes.NewReader([]byte{0x00, 0x00}))
	if err == nil {
		t.Fatal("expected error for truncated packet, got nil")
	}
}

func TestDecode_RecordCountMismatch(t *testing.T) {
	c := &Codec{}

	rec := buildAVLRecord(1719500000000, 1, 1214736700, 31238900, 50, 180, 8, 65, nil)

	// Build data field with header count 1 but trailer count 2
	var dataBuf bytes.Buffer
	dataBuf.WriteByte(codecIDLegacy)
	dataBuf.WriteByte(1)
	dataBuf.Write(rec)
	dataBuf.WriteByte(2) // wrong trailer count

	packet := wrapPacket(dataBuf.Bytes())

	frame, _ := c.Decode(bytes.NewReader(packet))
	_, err := c.Normalize(frame)
	if err == nil {
		t.Fatal("expected error for record count mismatch, got nil")
	}
}

func TestEncode_Command(t *testing.T) {
	c := &Codec{}

	encoded, err := c.Encode(protocol.Command{
		DeviceID: "123456789012345",
		Type:     protocol.CmdReboot,
	})
	if err != nil {
		t.Fatalf("Encode error: %v", err)
	}

	// Should be: 4-byte zero prefix + 4-byte length + data + 4-byte CRC
	if len(encoded) < 12 {
		t.Fatalf("encoded too short: %d bytes", len(encoded))
	}

	dataLen := binary.BigEndian.Uint32(encoded[4:8])
	data := encoded[8 : 8+dataLen]
	crc := binary.BigEndian.Uint32(encoded[8+dataLen : 12+dataLen])

	if string(data) != "reboot" {
		t.Fatalf("command data: got %q, want %q", string(data), "reboot")
	}
	if crc != crc32.ChecksumIEEE(data) {
		t.Fatalf("CRC mismatch: got 0x%08X, want 0x%08X", crc, crc32.ChecksumIEEE(data))
	}

	// Verify zero prefix
	for i := 0; i < 4; i++ {
		if encoded[i] != 0 {
			t.Fatalf("zero prefix byte %d: got 0x%02X, want 0x00", i, encoded[i])
		}
	}
}

func TestEncode_UnsupportedCommand(t *testing.T) {
	c := &Codec{}
	_, err := c.Encode(protocol.Command{
		DeviceID: "123",
		Type:     protocol.CmdAlarmConfirm,
	})
	if err == nil {
		t.Fatal("expected error for alarm confirm, got nil")
	}
}

func TestHandshake(t *testing.T) {
	c := &Codec{}

	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	imei := "123456789012345"

	done := make(chan error, 1)
	go func() {
		session, err := c.Handshake(serverConn)
		if err != nil {
			done <- err
			return
		}
		if session.DeviceID != imei {
			done <- fmt.Errorf("DeviceID: got %s, want %s", session.DeviceID, imei)
			return
		}
		if session.IMEI != imei {
			done <- fmt.Errorf("IMEI: got %s, want %s", session.IMEI, imei)
			return
		}
		if session.Protocol != "teltonika-fmb" {
			done <- fmt.Errorf("Protocol: got %s", session.Protocol)
			return
		}
		if !session.Authenticated {
			done <- fmt.Errorf("Authenticated: got false")
			return
		}
		done <- nil
	}()

	// Send IMEI: 2-byte length + IMEI bytes
	imeiBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(imeiBuf, uint16(len(imei)))
	clientConn.Write(imeiBuf)
	clientConn.Write([]byte(imei))

	// Read accept byte
	resp := make([]byte, 1)
	if _, err := io.ReadFull(clientConn, resp); err != nil {
		t.Fatalf("read accept: %v", err)
	}
	if resp[0] != 0x01 {
		t.Fatalf("accept byte: got 0x%02X, want 0x01", resp[0])
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("handshake failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("handshake timed out")
	}
}

func TestHandshake_InvalidIMEILength(t *testing.T) {
	c := &Codec{}

	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	done := make(chan error, 1)
	go func() {
		_, err := c.Handshake(serverConn)
		done <- err
	}()

	// Send invalid IMEI length (0)
	clientConn.Write([]byte{0x00, 0x00})

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected error for invalid IMEI length, got nil")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("handshake timed out")
	}
}

func TestDecodeAndNormalize_NegativeCoordinates(t *testing.T) {
	c := &Codec{}

	// Southern hemisphere + Western hemisphere
	rec := buildAVLRecord(1719500000000, 1, -583800000, -346000000, 25, 90, 6, 40, nil)
	dataField := buildAVLDataField(codecIDLegacy, [][]byte{rec})
	packet := wrapPacket(dataField)

	frame, _ := c.Decode(bytes.NewReader(packet))
	result, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	telem := result.([]protocol.NormalizedTelemetry)
	tel := telem[0]

	if tel.Longitude != -58.38 {
		t.Fatalf("longitude: got %f, want -58.38", tel.Longitude)
	}
	if tel.Latitude != -34.6 {
		t.Fatalf("latitude: got %f, want -34.6", tel.Latitude)
	}
}

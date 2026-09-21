package jtt808

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

type goldenFixture struct {
	Name             string  `json:"name"`
	Origin           string  `json:"origin"`
	Redaction        string  `json:"redaction"`
	WireHex          string  `json:"wire_hex"`
	MessageID        uint16  `json:"message_id"`
	Sequence         uint16  `json:"sequence"`
	DeviceID         string  `json:"device_id"`
	PayloadHex       string  `json:"payload_hex"`
	ExpectNormalized string  `json:"expect_normalized"`
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	Speed            float64 `json:"speed"`
	AlarmCount       int     `json:"alarm_count"`
	Versioned        bool    `json:"versioned"`
	ProtocolVersion  byte    `json:"protocol_version"`
}

func TestGoldenFixtures(t *testing.T) {
	paths, err := filepath.Glob("testdata/golden/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) < 6 {
		t.Fatalf("golden fixture count = %d, want at least 6", len(paths))
	}

	for _, path := range paths {
		path := path
		t.Run(filepath.Base(path), func(t *testing.T) {
			fixture := readGoldenFixture(t, path)
			if fixture.Name+".json" != filepath.Base(path) {
				t.Fatalf("fixture name %q does not match filename", fixture.Name)
			}
			wire := decodeFixtureHex(t, fixture.WireHex)
			frame, err := (&Codec{}).Decode(bytes.NewReader(wire))
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			if frame.MessageID != fixture.MessageID || frame.SeqNum != fixture.Sequence || frame.DeviceID != fixture.DeviceID {
				t.Fatalf("decoded header = id 0x%04X seq %d device %q", frame.MessageID, frame.SeqNum, frame.DeviceID)
			}
			if got := hex.EncodeToString(frame.Raw); got != fixture.PayloadHex {
				t.Fatalf("payload = %s, want %s", got, fixture.PayloadHex)
			}
			metadata := headerMetadata(frame)
			if metadata.Versioned != fixture.Versioned || metadata.ProtocolVersion != fixture.ProtocolVersion {
				t.Fatalf("metadata = %+v", metadata)
			}
			assertGoldenNormalization(t, fixture, frame)
		})
	}
}

func readGoldenFixture(t *testing.T, path string) goldenFixture {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture goldenFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Name == "" || fixture.Origin == "" || fixture.Redaction == "" {
		t.Fatalf("fixture provenance is incomplete: %+v", fixture)
	}
	return fixture
}

func decodeFixtureHex(t *testing.T, value string) []byte {
	t.Helper()
	decoded, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}

func assertGoldenNormalization(t *testing.T, fixture goldenFixture, frame *protocol.Frame) {
	t.Helper()
	if fixture.ExpectNormalized == "skip" {
		return
	}
	normalized, err := (&Codec{}).Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	switch fixture.ExpectNormalized {
	case "nil":
		if normalized != nil {
			t.Fatalf("normalized = %T, want nil", normalized)
		}
	case "telemetry":
		telemetry, ok := normalized.(*protocol.NormalizedTelemetry)
		if !ok {
			t.Fatalf("normalized = %T, want telemetry", normalized)
		}
		if telemetry.Latitude != fixture.Latitude || telemetry.Longitude != fixture.Longitude || telemetry.Speed != fixture.Speed {
			t.Fatalf("telemetry position/speed = %f,%f %.1f", telemetry.Latitude, telemetry.Longitude, telemetry.Speed)
		}
		if len(telemetry.Alarms) != fixture.AlarmCount {
			t.Fatalf("alarm count = %d, want %d", len(telemetry.Alarms), fixture.AlarmCount)
		}
	case "ack":
		ack, ok := normalized.(*protocol.Ack)
		if !ok {
			t.Fatalf("normalized = %T, want ack", normalized)
		}
		if ack.SeqNum != 4 || !ack.Success || !strings.Contains(ack.Detail, "0x0200") {
			t.Fatalf("ack = %+v", ack)
		}
	default:
		t.Fatalf("unknown expect_normalized value %q", fixture.ExpectNormalized)
	}
}

func TestGoldenHeartbeatPlatformAck(t *testing.T) {
	fixture := readGoldenFixture(t, "testdata/golden/openfms-synthetic-legacy-0002-heartbeat.json")
	frame, err := (&Codec{}).Decode(bytes.NewReader(decodeFixtureHex(t, fixture.WireHex)))
	if err != nil {
		t.Fatal(err)
	}
	ackWire, err := (&Codec{}).EncodeAck(frame)
	if err != nil {
		t.Fatal(err)
	}
	ackFrame, err := (&Codec{}).Decode(bytes.NewReader(ackWire))
	if err != nil {
		t.Fatal(err)
	}
	if ackFrame.MessageID != 0x8001 || hex.EncodeToString(ackFrame.Raw) != "0003000200" {
		t.Fatalf("platform ack = id 0x%04X body %x", ackFrame.MessageID, ackFrame.Raw)
	}
}

func TestRegistrationAckWireContract(t *testing.T) {
	ackFrame, err := (&Codec{}).Decode(bytes.NewReader(buildRegistrationAck(7, "013800001002", 0, "openfms")))
	if err != nil {
		t.Fatal(err)
	}
	if ackFrame.MessageID != 0x8100 || hex.EncodeToString(ackFrame.Raw) != "0007006f70656e666d73" {
		t.Fatalf("registration ack = id 0x%04X body %x", ackFrame.MessageID, ackFrame.Raw)
	}
}

func TestVersionedAckIsExplicitlyUnsupported(t *testing.T) {
	fixture := readGoldenFixture(t, "testdata/golden/openfms-synthetic-2019-0002-versioned-header.json")
	frame, err := (&Codec{}).Decode(bytes.NewReader(decodeFixtureHex(t, fixture.WireHex)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (&Codec{}).EncodeAck(frame); err == nil || !strings.Contains(err.Error(), "2019 acknowledgment") {
		t.Fatalf("ack error = %v", err)
	}
}

func TestHandshakeRejectsVersionedRegistration(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	t.Cleanup(func() { _ = serverConn.Close(); _ = clientConn.Close() })
	setPipeDeadline(t, serverConn, clientConn)
	done := make(chan error, 1)
	go func() {
		_, err := (&Codec{}).Handshake(serverConn)
		done <- err
	}()

	wire := buildVersionedTestWire(0x0100, "00138000010020000001", 1, nil)
	if _, err := clientConn.Write(wire); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil || !strings.Contains(err.Error(), "2019 registration handshake") {
		t.Fatalf("handshake error = %v", err)
	}
}

func TestHandshakeRejectsAuthenticationIdentityMismatch(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	t.Cleanup(func() { _ = serverConn.Close(); _ = clientConn.Close() })
	setPipeDeadline(t, serverConn, clientConn)
	codec := newTestCodec()
	done := make(chan error, 1)
	go func() {
		_, err := codec.Handshake(serverConn)
		done <- err
	}()

	registration, err := EncodeRegistration("13800001002")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := clientConn.Write(registration); err != nil {
		t.Fatal(err)
	}
	if _, err := (&Codec{}).Decode(clientConn); err != nil {
		t.Fatalf("registration ack: %v", err)
	}
	authentication, err := EncodeAuth("13999990001", "openfms")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := clientConn.Write(authentication); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil || !strings.Contains(err.Error(), "authentication identity mismatch") {
		t.Fatalf("handshake error = %v", err)
	}
}

func TestDecodeRejectsMalformedFrames(t *testing.T) {
	tests := []struct {
		name    string
		wire    []byte
		wantErr string
	}{
		{name: "invalid escape", wire: []byte{0x7e, 0x7d, 0x03, 0x7e}, wantErr: "invalid escape sequence"},
		{name: "truncated escape", wire: []byte{0x7e, 0x7d, 0x7e}, wantErr: "truncated escape sequence"},
		{name: "invalid BCD identity", wire: buildTestWire(0x0002, 0, []byte{0x01, 0x38, 0x00, 0x00, 0x10, 0xfa}, 1, nil), wantErr: "invalid terminal identity BCD"},
		{name: "encrypted", wire: buildTestWire(0x0002, 0x0400, []byte{0x01, 0x38, 0x00, 0x00, 0x10, 0x02}, 1, nil), wantErr: "encrypted frame is unsupported"},
		{name: "packetized", wire: buildTestWire(0x0200, subpackageFlag|1, []byte{0x01, 0x38, 0x00, 0x00, 0x10, 0x02}, 1, []byte{0x00, 0x02, 0x00, 0x01, 0xff}), wantErr: "packetized frame is unsupported"},
		{name: "packet metadata missing", wire: buildTestWire(0x0200, subpackageFlag, []byte{0x01, 0x38, 0x00, 0x00, 0x10, 0x02}, 1, nil), wantErr: "packetized frame missing package metadata"},
		{name: "oversized frame", wire: append(append([]byte{flagByte}, bytes.Repeat([]byte{0x01}, maxEscapedFrameBytes+1)...), flagByte), wantErr: "frame exceeds"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := (&Codec{}).Decode(bytes.NewReader(tc.wire))
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestDecodeRejectsChecksumAndLengthMismatch(t *testing.T) {
	fixture := readGoldenFixture(t, "testdata/golden/openfms-synthetic-legacy-0002-heartbeat.json")
	wire := decodeFixtureHex(t, fixture.WireHex)
	wire[len(wire)-2] ^= 0x01
	if _, err := (&Codec{}).Decode(bytes.NewReader(wire)); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("checksum error = %v", err)
	}

	wire = decodeFixtureHex(t, fixture.WireHex)
	wire[4] = 1
	if _, err := (&Codec{}).Decode(bytes.NewReader(wire)); err == nil || !strings.Contains(err.Error(), "body length mismatch") {
		t.Fatalf("length error = %v", err)
	}
}

func TestIdentityAndTimestampValidation(t *testing.T) {
	if _, err := stringToBCDPhone("13800X01002"); err == nil || !strings.Contains(err.Error(), "non-decimal") {
		t.Fatalf("phone validation error = %v", err)
	}
	if _, err := parseBCDTime([6]byte{0x26, 0x02, 0x30, 0x12, 0x00, 0x00}); err == nil || !strings.Contains(err.Error(), "calendar date") {
		t.Fatalf("timestamp validation error = %v", err)
	}
}

func buildTestWire(messageID, properties uint16, phone []byte, sequence uint16, tail []byte) []byte {
	body := binary.BigEndian.AppendUint16(nil, messageID)
	body = binary.BigEndian.AppendUint16(body, properties)
	body = append(body, phone...)
	body = binary.BigEndian.AppendUint16(body, sequence)
	body = append(body, tail...)
	body = append(body, xorChecksum(body))
	return append([]byte{flagByte}, append(escape(body), flagByte)...)
}

func buildVersionedTestWire(messageID uint16, phone string, sequence uint16, payload []byte) []byte {
	phoneBytes := make([]byte, versionedPhoneBytes)
	for i := range phoneBytes {
		hi := phone[i*2] - '0'
		lo := phone[i*2+1] - '0'
		phoneBytes[i] = (hi << 4) | lo
	}
	body := binary.BigEndian.AppendUint16(nil, messageID)
	body = binary.BigEndian.AppendUint16(body, versionFlag|uint16(len(payload)))
	body = append(body, 1)
	body = append(body, phoneBytes...)
	body = binary.BigEndian.AppendUint16(body, sequence)
	body = append(body, payload...)
	body = append(body, xorChecksum(body))
	return append([]byte{flagByte}, append(escape(body), flagByte)...)
}

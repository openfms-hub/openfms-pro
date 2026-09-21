package jtt808

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

func TestEscapeUnescape(t *testing.T) {
	original := []byte{0x7e, 0x01, 0x7d, 0x02, 0x7e}
	escaped := escape(original)
	if !bytes.Contains(escaped, []byte{0x7d, 0x02}) {
		t.Fatalf("escape did not escape 0x7e: % x", escaped)
	}
	if !bytes.Contains(escaped, []byte{0x7d, 0x01}) {
		t.Fatalf("escape did not escape 0x7d: % x", escaped)
	}
	unescaped, err := unescape(escaped)
	if err != nil {
		t.Fatalf("unescape: %v", err)
	}
	if !bytes.Equal(unescaped, original) {
		t.Fatalf("round-trip failed: got % x, want % x", unescaped, original)
	}
}

func TestXorChecksum(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03, 0x04}
	expected := byte(0x01 ^ 0x02 ^ 0x03 ^ 0x04)
	got := xorChecksum(data)
	if got != expected {
		t.Fatalf("checksum: got 0x%02X, want 0x%02X", got, expected)
	}
}

func TestStringToBCDPhone(t *testing.T) {
	bcd, err := stringToBCDPhone("12345678901")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(bcd) != 6 {
		t.Fatalf("expected 6 BCD bytes, got %d", len(bcd))
	}
	if bcd[0] != 0x01 {
		t.Fatalf("first BCD byte: got 0x%02X, want 0x01", bcd[0])
	}
}

func TestParseBCDTime(t *testing.T) {
	bcd := [6]byte{0x26, 0x06, 0x23, 0x14, 0x30, 0x00}
	ts, err := parseBCDTime(bcd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts.Year() != 2026 || ts.Month() != 6 || ts.Day() != 23 {
		t.Fatalf("date: got %v", ts)
	}
	if ts.Hour() != 14 || ts.Minute() != 30 {
		t.Fatalf("time: got %v", ts)
	}
}

func TestBCDByte(t *testing.T) {
	tests := []struct {
		input  int
		expect byte
	}{
		{0, 0x00}, {5, 0x05}, {10, 0x10}, {23, 0x23}, {59, 0x59}, {99, 0x99},
	}
	for _, tc := range tests {
		got := bcdByte(tc.input)
		if got != tc.expect {
			t.Fatalf("bcdByte(%d): got 0x%02X, want 0x%02X", tc.input, got, tc.expect)
		}
	}
}

func TestCodecNamePort(t *testing.T) {
	c := &Codec{}
	if c.Name() != "jtt808" {
		t.Fatalf("name: got %s", c.Name())
	}
	if c.Port() != 7611 {
		t.Fatalf("port: got %d", c.Port())
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	c := &Codec{}
	phone := "012345678901"

	locationData, err := EncodeLocationReport(phone, 39.912345, 116.407123, 35.5, 180.0, 50.0, time.Date(2026, 6, 24, 10, 30, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("EncodeLocationReport: %v", err)
	}

	reader := bytes.NewReader(locationData)
	frame, err := c.Decode(reader)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	if frame.MessageID != 0x0200 {
		t.Fatalf("message ID: got 0x%04X, want 0x0200", frame.MessageID)
	}
	if frame.DeviceID != phone {
		t.Fatalf("device ID: got %s, want %s", frame.DeviceID, phone)
	}

	telemetry, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	tel, ok := telemetry.(*protocol.NormalizedTelemetry)
	if !ok {
		t.Fatalf("expected *NormalizedTelemetry, got %T", telemetry)
	}

	if tel.Latitude < 39.91 || tel.Latitude > 39.92 {
		t.Fatalf("latitude: got %f", tel.Latitude)
	}
	if tel.Longitude < 116.40 || tel.Longitude > 116.41 {
		t.Fatalf("longitude: got %f", tel.Longitude)
	}
	if tel.Speed < 35.4 || tel.Speed > 35.6 {
		t.Fatalf("speed: got %f", tel.Speed)
	}
	if tel.Heading != 180.0 {
		t.Fatalf("heading: got %f", tel.Heading)
	}
}

func TestNormalizeLocationProvidesObservedIdentityWithoutBCDPadding(t *testing.T) {
	c := &Codec{}
	phone := "13800001002"

	locationData, err := EncodeLocationReport(phone, 31.2, 121.4, 10, 90, 8, time.Date(2026, 7, 15, 10, 30, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("EncodeLocationReport: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(locationData))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.DeviceID != "013800001002" {
		t.Fatalf("frame device ID: got %s, want padded BCD identity", frame.DeviceID)
	}

	normalized, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	telemetry := normalized.(*protocol.NormalizedTelemetry)
	if telemetry.DeviceID != "013800001002" {
		t.Fatalf("telemetry raw device ID: got %s", telemetry.DeviceID)
	}
	if telemetry.ObservedDeviceID != phone {
		t.Fatalf("observed device ID: got %s, want %s", telemetry.ObservedDeviceID, phone)
	}
	if telemetry.Protocol != "jtt808" {
		t.Fatalf("protocol: got %s", telemetry.Protocol)
	}
}

func TestHeartbeatRoundTrip(t *testing.T) {
	c := &Codec{}
	phone := "012345678901"

	hb, err := EncodeHeartbeat(phone)
	if err != nil {
		t.Fatalf("EncodeHeartbeat: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(hb))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x0002 {
		t.Fatalf("message ID: got 0x%04X, want 0x0002", frame.MessageID)
	}

	result, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize heartbeat: %v", err)
	}
	if result != nil {
		t.Fatalf("heartbeat normalize should return nil")
	}

	ack, err := c.EncodeAck(frame)
	if err != nil {
		t.Fatalf("EncodeAck: %v", err)
	}
	if ack == nil {
		t.Fatalf("ack should not be nil for heartbeat")
	}
}

func TestRegistrationRoundTrip(t *testing.T) {
	c := &Codec{}
	phone := "012345678901"

	reg, err := EncodeRegistration(phone)
	if err != nil {
		t.Fatalf("EncodeRegistration: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(reg))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x0100 {
		t.Fatalf("message ID: got 0x%04X, want 0x0100", frame.MessageID)
	}
	if frame.DeviceID != phone {
		t.Fatalf("device ID: got %s, want %s", frame.DeviceID, phone)
	}
}

func TestRegistrationWithOptions(t *testing.T) {
	c := &Codec{}
	reg, err := EncodeRegistrationWithOptions("012345678901", RegistrationOptions{
		ProvinceID:        31,
		CityID:            1,
		ManufacturerID:    "OPENFMS",
		TerminalModel:     "OPENFMS-MDVR-SIM",
		TerminalID:        "T012345678901",
		PlateColor:        2,
		VehicleIdentifier: "SH12345",
	})
	if err != nil {
		t.Fatalf("EncodeRegistrationWithOptions: %v", err)
	}
	frame, err := c.Decode(bytes.NewReader(reg))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x0100 {
		t.Fatalf("message ID: got 0x%04X, want 0x0100", frame.MessageID)
	}
	if got := binary.BigEndian.Uint16(frame.Raw[0:2]); got != 31 {
		t.Fatalf("province: got %d, want 31", got)
	}
	if got := binary.BigEndian.Uint16(frame.Raw[2:4]); got != 1 {
		t.Fatalf("city: got %d, want 1", got)
	}
	if !bytes.Contains(frame.Raw, []byte("OPENFMS-MDVR-SIM")) || !bytes.Contains(frame.Raw, []byte("SH12345")) {
		t.Fatalf("registration body missing configured fields: %q", frame.Raw)
	}
}

func TestAuthRoundTrip(t *testing.T) {
	c := &Codec{}
	phone := "012345678901"

	auth, err := EncodeAuth(phone, "authcode123")
	if err != nil {
		t.Fatalf("EncodeAuth: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(auth))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x0102 {
		t.Fatalf("message ID: got 0x%04X, want 0x0102", frame.MessageID)
	}
}

func TestEncodeCommandPositionQuery(t *testing.T) {
	c := &Codec{}
	cmd := protocol.Command{
		DeviceID: "012345678901",
		Type:     protocol.CmdPositionQuery,
	}
	data, err := c.Encode(cmd)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x8201 {
		t.Fatalf("message ID: got 0x%04X, want 0x8201", frame.MessageID)
	}
}

func TestEncodeCommandSetPositionReportInterval(t *testing.T) {
	c := &Codec{}
	data, err := c.Encode(protocol.Command{
		DeviceID: "012345678901",
		Type:     protocol.CmdSetParams,
		Params:   map[string]any{"interval_seconds": 10},
	})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x8103 {
		t.Fatalf("message ID: got 0x%04X, want 0x8103", frame.MessageID)
	}
	if len(frame.Raw) != 10 {
		t.Fatalf("body length: got %d, want 10", len(frame.Raw))
	}
	if frame.Raw[0] != 1 {
		t.Fatalf("param count: got %d, want 1", frame.Raw[0])
	}
	if got := binary.BigEndian.Uint32(frame.Raw[1:5]); got != 0x0029 {
		t.Fatalf("param id: got 0x%08X, want 0x00000029", got)
	}
	if frame.Raw[5] != 4 {
		t.Fatalf("param length: got %d, want 4", frame.Raw[5])
	}
	if got := binary.BigEndian.Uint32(frame.Raw[6:10]); got != 10 {
		t.Fatalf("interval: got %d, want 10", got)
	}
}

func TestEncodeTerminalUniversalResponse(t *testing.T) {
	c := &Codec{}
	data, err := EncodeTerminalUniversalResponse("012345678901", 7, 0x8103, 0)
	if err != nil {
		t.Fatalf("EncodeTerminalUniversalResponse: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x0001 {
		t.Fatalf("message ID: got 0x%04X, want 0x0001", frame.MessageID)
	}
	ack, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	normalized := ack.(*protocol.Ack)
	if !normalized.Success || normalized.SeqNum != 7 {
		t.Fatalf("ack: got %#v", normalized)
	}
}

func TestEncodePositionQueryResponse(t *testing.T) {
	data, err := EncodePositionQueryResponse("13800001002", 31.2, 121.4, 20, 90, 8, time.Now(), LocationOptions{Status: 1})
	if err != nil {
		t.Fatal(err)
	}
	frame, err := (&Codec{}).Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if frame.MessageID != 0x0201 {
		t.Fatalf("message ID: got 0x%04X, want 0x0201", frame.MessageID)
	}
}

func TestEncodeCommandReboot(t *testing.T) {
	c := &Codec{}
	cmd := protocol.Command{
		DeviceID: "012345678901",
		Type:     protocol.CmdReboot,
	}
	data, err := c.Encode(cmd)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x8105 {
		t.Fatalf("message ID: got 0x%04X, want 0x8105", frame.MessageID)
	}
	if len(frame.Raw) != 1 || frame.Raw[0] != 0x04 {
		t.Fatalf("terminal control command word: got % x, want 04", frame.Raw)
	}
}

func TestEncodeCommandQueryParams(t *testing.T) {
	c := &Codec{}
	data, err := c.Encode(protocol.Command{
		DeviceID: "012345678901",
		Type:     protocol.CmdQueryParams,
	})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x8104 {
		t.Fatalf("message ID: got 0x%04X, want 0x8104", frame.MessageID)
	}
	if len(frame.Raw) != 0 {
		t.Fatalf("query params body should be empty, got % x", frame.Raw)
	}
}

func TestEncodeCommandAlarmConfirm(t *testing.T) {
	c := &Codec{}
	data, err := c.Encode(protocol.Command{
		DeviceID: "012345678901",
		Type:     protocol.CmdAlarmConfirm,
	})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x8203 {
		t.Fatalf("message ID: got 0x%04X, want 0x8203", frame.MessageID)
	}
}

func TestEncodeTerminalParameterQueryResponse(t *testing.T) {
	c := &Codec{}
	data, err := EncodeTerminalParameterQueryResponse("012345678901", 9, map[string]any{
		"interval_seconds":   10,
		"heartbeat_interval": 20,
	})
	if err != nil {
		t.Fatalf("EncodeTerminalParameterQueryResponse: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x0104 {
		t.Fatalf("message ID: got 0x%04X, want 0x0104", frame.MessageID)
	}
	if got := binary.BigEndian.Uint16(frame.Raw[0:2]); got != 9 {
		t.Fatalf("response seq: got %d, want 9", got)
	}
	if frame.Raw[2] != 2 {
		t.Fatalf("param count: got %d, want 2", frame.Raw[2])
	}
	normalized, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize 0x0104: %v", err)
	}
	if normalized != nil {
		t.Fatalf("terminal parameter response should not publish normalized data")
	}
}

func TestEncodeTerminalParameterQueryResponseAllowsEmptyParameterList(t *testing.T) {
	c := &Codec{}
	data, err := EncodeTerminalParameterQueryResponse("012345678901", 9, nil)
	if err != nil {
		t.Fatalf("EncodeTerminalParameterQueryResponse: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if frame.MessageID != 0x0104 {
		t.Fatalf("message ID: got 0x%04X, want 0x0104", frame.MessageID)
	}
	if len(frame.Raw) != 3 || frame.Raw[2] != 0 {
		t.Fatalf("empty parameter response body: % x", frame.Raw)
	}
}

func TestEncodeAckForLocationReport(t *testing.T) {
	c := &Codec{}
	phone := "012345678901"

	loc, err := EncodeLocationReport(phone, 39.9, 116.4, 30, 90, 50, time.Now())
	if err != nil {
		t.Fatalf("EncodeLocationReport: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(loc))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	ack, err := c.EncodeAck(frame)
	if err != nil {
		t.Fatalf("EncodeAck: %v", err)
	}
	if ack == nil {
		t.Fatalf("ack should not be nil for 0x0200")
	}

	ackFrame, err := c.Decode(bytes.NewReader(ack))
	if err != nil {
		t.Fatalf("Decode ack: %v", err)
	}
	if ackFrame.MessageID != 0x8001 {
		t.Fatalf("ack message ID: got 0x%04X, want 0x8001", ackFrame.MessageID)
	}
}

func TestHandshakeWithPipe(t *testing.T) {
	c := newTestCodec()
	phone := "012345678901"

	connA, connB := net.Pipe()
	t.Cleanup(func() { _ = connA.Close(); _ = connB.Close() })
	setPipeDeadline(t, connA, connB)

	done := make(chan error, 1)
	go func() {
		_, err := c.Handshake(connB)
		done <- err
	}()

	reg, err := EncodeRegistration(phone)
	if err != nil {
		t.Fatalf("EncodeRegistration: %v", err)
	}
	if _, err := connA.Write(reg); err != nil {
		t.Fatalf("write registration: %v", err)
	}

	buf := make([]byte, 1024)
	connA.SetReadDeadline(time.Now().Add(5 * time.Second))
	n, err := connA.Read(buf)
	if err != nil {
		t.Fatalf("read reg ack: %v", err)
	}
	regAckFrame, err := c.Decode(bytes.NewReader(buf[:n]))
	if err != nil {
		t.Fatalf("decode reg ack: %v", err)
	}
	if regAckFrame.MessageID != 0x8100 {
		t.Fatalf("expected 0x8100, got 0x%04X", regAckFrame.MessageID)
	}
	if len(regAckFrame.Raw) != 46 || regAckFrame.Raw[2] != 0 {
		t.Fatalf("invalid registration ack body: %x", regAckFrame.Raw)
	}
	authToken := string(regAckFrame.Raw[3:])

	auth, err := EncodeAuth(phone, authToken)
	if err != nil {
		t.Fatalf("EncodeAuth: %v", err)
	}
	if _, err := connA.Write(auth); err != nil {
		t.Fatalf("write auth: %v", err)
	}

	connA.SetReadDeadline(time.Now().Add(5 * time.Second))
	n, err = connA.Read(buf)
	if err != nil {
		t.Fatalf("read auth ack: %v", err)
	}
	authAckFrame, err := c.Decode(bytes.NewReader(buf[:n]))
	if err != nil || authAckFrame.MessageID != 0x8001 || len(authAckFrame.Raw) != 5 || authAckFrame.Raw[4] != 0 {
		t.Fatalf("invalid authentication ack: frame=%+v err=%v", authAckFrame, err)
	}

	if err := <-done; err != nil {
		t.Fatalf("Handshake: %v", err)
	}
}

func TestParseAlarms(t *testing.T) {
	alarms := parseAlarms(0x01)
	if len(alarms) != 1 || alarms[0].Type != protocol.AlarmSOS {
		t.Fatalf("expected SOS alarm, got %v", alarms)
	}

	alarms = parseAlarms(0x02)
	if len(alarms) != 1 || alarms[0].Type != protocol.AlarmOverspeed {
		t.Fatalf("expected overspeed alarm, got %v", alarms)
	}

	alarms = parseAlarms(0x03)
	if len(alarms) != 2 {
		t.Fatalf("expected 2 alarms, got %d", len(alarms))
	}

	alarms = parseAlarms(0x04)
	if len(alarms) != 1 || alarms[0].Type != protocol.AlarmFatigueDriving {
		t.Fatalf("expected fatigue driving alarm, got %v", alarms)
	}

	alarms = parseAlarms(0x08)
	if len(alarms) != 1 || alarms[0].Type != protocol.AlarmPositioningFault {
		t.Fatalf("expected positioning fault alarm, got %v", alarms)
	}

	alarms = parseAlarms(0)
	if len(alarms) != 0 {
		t.Fatalf("expected 0 alarms, got %d", len(alarms))
	}
}

func TestLocationReportWithOptionalItems(t *testing.T) {
	c := &Codec{}
	phone := "012345678901"
	odometer := 12345.6
	fuel := 67.0
	temperature := 24.0
	satellites := 11

	loc, err := EncodeLocationReportWithOptions(phone, 39.912345, 116.407123, 35.5, 180.0, 50.0, time.Date(2026, 6, 24, 10, 30, 0, 0, time.UTC), LocationOptions{
		AlarmFlag:   0x03,
		Status:      0x01,
		Odometer:    &odometer,
		FuelLevel:   &fuel,
		Temperature: &temperature,
		Satellites:  &satellites,
	})
	if err != nil {
		t.Fatalf("EncodeLocationReport: %v", err)
	}

	frame, err := c.Decode(bytes.NewReader(loc))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	tel, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	telemetry := tel.(*protocol.NormalizedTelemetry)

	if !telemetry.Ignition {
		t.Fatalf("ignition should be true (status=0x01)")
	}
	if len(telemetry.Alarms) != 2 {
		t.Fatalf("alarms: got %d, want 2", len(telemetry.Alarms))
	}
	if telemetry.Odometer < 12345.5 || telemetry.Odometer > 12345.7 {
		t.Fatalf("odometer: got %f", telemetry.Odometer)
	}
	if telemetry.FuelLevel == nil || *telemetry.FuelLevel != 67 {
		t.Fatalf("fuel level: got %v", telemetry.FuelLevel)
	}
	if telemetry.Temperature == nil || *telemetry.Temperature != 24 {
		t.Fatalf("temperature: got %v", telemetry.Temperature)
	}
	if telemetry.Satellites != 11 {
		t.Fatalf("satellites: got %d", telemetry.Satellites)
	}
}

func TestMultipleFramesInStream(t *testing.T) {
	c := &Codec{}
	phone := "012345678901"

	loc1, _ := EncodeLocationReport(phone, 39.91, 116.40, 30, 90, 50, time.Now())
	hb, _ := EncodeHeartbeat(phone)
	loc2, _ := EncodeLocationReport(phone, 39.92, 116.41, 40, 180, 55, time.Now())

	stream := append(append(loc1, hb...), loc2...)
	reader := bytes.NewReader(stream)

	frame1, err := c.Decode(reader)
	if err != nil {
		t.Fatalf("Decode frame 1: %v", err)
	}
	if frame1.MessageID != 0x0200 {
		t.Fatalf("frame 1: expected 0x0200, got 0x%04X", frame1.MessageID)
	}

	frame2, err := c.Decode(reader)
	if err != nil {
		t.Fatalf("Decode frame 2: %v", err)
	}
	if frame2.MessageID != 0x0002 {
		t.Fatalf("frame 2: expected 0x0002, got 0x%04X", frame2.MessageID)
	}

	frame3, err := c.Decode(reader)
	if err != nil {
		t.Fatalf("Decode frame 3: %v", err)
	}
	if frame3.MessageID != 0x0200 {
		t.Fatalf("frame 3: expected 0x0200, got 0x%04X", frame3.MessageID)
	}
}

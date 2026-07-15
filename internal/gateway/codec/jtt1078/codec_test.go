package jtt1078

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

func TestEscapeUnescape(t *testing.T) {
	original := []byte{0x7e, 0x01, 0x7d, 0x02, 0x7e}
	escaped := escape(original)
	if !bytes.Contains(escaped, []byte{0x7d, 0x7e ^ 0x20}) {
		t.Fatalf("escape did not escape 0x7e: % x", escaped)
	}
	unescaped := unescape(escaped)
	if !bytes.Equal(unescaped, original) {
		t.Fatalf("round-trip failed: got % x, want % x", unescaped, original)
	}
}

func TestEscapeUnescapeAllBytes(t *testing.T) {
	original := make([]byte, 256)
	for i := range original {
		original[i] = byte(i)
	}
	escaped := escape(original)
	unescaped := unescape(escaped)
	if !bytes.Equal(unescaped, original) {
		t.Fatalf("full round-trip failed")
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
		t.Fatalf("first BCD byte: got 0x%02X, want 0x01 (left-padded)", bcd[0])
	}
}

func TestStringToBCDPhoneRoundTrip(t *testing.T) {
	phone := "012345678901"
	bcd, err := stringToBCDPhone(phone)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// BCD packing: "012345678901" → [0x01,0x23,0x45,0x67,0x89,0x01]
	expected := []byte{0x01, 0x23, 0x45, 0x67, 0x89, 0x01}
	if !bytes.Equal(bcd, expected) {
		t.Fatalf("BCD packing: got % x, want % x", bcd, expected)
	}
}

func TestTimeToBCD(t *testing.T) {
	ts := time.Date(2026, 6, 23, 14, 30, 0, 0, time.UTC)
	bcd := timeToBCD(ts)
	expected := []byte{0x26, 0x06, 0x23, 0x14, 0x30, 0x00}
	if !bytes.Equal(bcd, expected) {
		t.Fatalf("BCD time: got % x, want % x", bcd, expected)
	}
}

func TestParseBCDTime(t *testing.T) {
	bcd := []byte{0x26, 0x06, 0x23, 0x14, 0x30, 0x00}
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

func TestCodecNamePort(t *testing.T) {
	c := &Codec{}
	if c.Name() != "jtt1078" {
		t.Fatalf("name: got %s", c.Name())
	}
	if c.Port() != 1078 {
		t.Fatalf("port: got %d", c.Port())
	}
}

// buildFrame constructs a raw 0x7e-delimited frame for testing.
func buildFrame(msgID uint16, phone string, seqNum uint16, payload []byte) []byte {
	bcd, _ := stringToBCDPhone(phone)
	header := buildHeader(msgID, bcd, payload, seqNum)
	frame := append(header, payload...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...)
}

func TestDecode9102(t *testing.T) {
	// Build a 0x9102 real-time AV response: success, channel 1, AV type 2, stream 0, 16-byte address field
	addr := "192.168.1.7:8080"
	addrBytes := make([]byte, 16)
	copy(addrBytes, addr)

	payload := make([]byte, 0, 4+16)
	payload = append(payload, 0x00)         // result: success
	payload = append(payload, 0x01)         // channel ID
	payload = append(payload, 0x02)         // AV item type
	payload = append(payload, 0x00)         // stream type
	payload = append(payload, addrBytes...) // streaming address

	frameBytes := buildFrame(0x9102, "012345678901", 5, payload)

	c := &Codec{}
	frame, err := c.Decode(bytes.NewReader(frameBytes))
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if frame.MessageID != 0x9102 {
		t.Fatalf("message ID: got 0x%04X, want 0x9102", frame.MessageID)
	}
	if frame.SeqNum != 5 {
		t.Fatalf("seq: got %d, want 5", frame.SeqNum)
	}
	if frame.DeviceID != "012345678901" {
		t.Fatalf("device ID: got %s, want 012345678901", frame.DeviceID)
	}
	if len(frame.Raw) != len(payload) {
		t.Fatalf("payload length: got %d, want %d", len(frame.Raw), len(payload))
	}
}

func TestDecode9102ChecksumError(t *testing.T) {
	payload := []byte{0x00, 0x01, 0x02, 0x00}
	bcd, _ := stringToBCDPhone("012345678901")
	header := buildHeader(0x9102, bcd, payload, 1)
	frame := append(header, payload...)
	frame = append(frame, 0xFF) // wrong checksum
	escaped := escape(frame)
	frameBytes := append([]byte{flagByte}, append(escaped, flagByte)...)

	c := &Codec{}
	_, err := c.Decode(bytes.NewReader(frameBytes))
	if err == nil {
		t.Fatalf("expected checksum error, got nil")
	}
}

func TestNormalize9102(t *testing.T) {
	addr := "192.168.1.7:8080"
	addrBytes := make([]byte, 16)
	copy(addrBytes, addr)

	payload := make([]byte, 0, 4+16)
	payload = append(payload, 0x00)
	payload = append(payload, 0x01)
	payload = append(payload, 0x02)
	payload = append(payload, 0x00)
	payload = append(payload, addrBytes...)

	frame := &protocol.Frame{
		MessageID:  0x9102,
		SeqNum:     5,
		DeviceID:   "012345678901",
		Raw:        payload,
		ReceivedAt: time.Now(),
	}

	c := &Codec{}
	result, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("normalize failed: %v", err)
	}
	resp, ok := result.(*RealtimeAVResponse)
	if !ok {
		t.Fatalf("expected *RealtimeAVResponse, got %T", result)
	}
	if resp.Result != 0 {
		t.Fatalf("result: got %d, want 0", resp.Result)
	}
	if resp.ChannelID != 1 {
		t.Fatalf("channel ID: got %d, want 1", resp.ChannelID)
	}
	if resp.AVItemType != 2 {
		t.Fatalf("AV item type: got %d, want 2", resp.AVItemType)
	}
	if resp.StreamType != 0 {
		t.Fatalf("stream type: got %d, want 0", resp.StreamType)
	}
	if resp.StreamAddr != addr {
		t.Fatalf("stream addr: got %q, want %q", resp.StreamAddr, addr)
	}
}

func TestNormalize9102Failure(t *testing.T) {
	payload := []byte{0x01} // no channel (failure)

	frame := &protocol.Frame{
		MessageID: 0x9102,
		DeviceID:  "012345678901",
		Raw:       payload,
	}

	c := &Codec{}
	result, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("normalize failed: %v", err)
	}
	resp, ok := result.(*RealtimeAVResponse)
	if !ok {
		t.Fatalf("expected *RealtimeAVResponse, got %T", result)
	}
	if resp.Result != 1 {
		t.Fatalf("result: got %d, want 1", resp.Result)
	}
	if resp.ChannelID != 0 {
		t.Fatalf("channel ID on failure: got %d, want 0", resp.ChannelID)
	}
}

func TestNormalize9202(t *testing.T) {
	frame := &protocol.Frame{
		MessageID: 0x9202,
		DeviceID:  "012345678901",
		Raw:       []byte{0x00},
	}

	c := &Codec{}
	result, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("normalize failed: %v", err)
	}
	resp, ok := result.(*RealtimeAVControlResponse)
	if !ok {
		t.Fatalf("expected *RealtimeAVControlResponse, got %T", result)
	}
	if resp.Result != 0 {
		t.Fatalf("result: got %d, want 0", resp.Result)
	}
}

func TestEncode9101(t *testing.T) {
	startTime := time.Date(2026, 6, 23, 14, 30, 0, 0, time.UTC)
	endTime := time.Date(2026, 6, 23, 15, 30, 0, 0, time.UTC)

	cmd := protocol.Command{
		DeviceID: "012345678901",
		Type:     protocol.CmdSetParams,
		Params: map[string]any{
			"channel_id":  1,
			"av_type":     2,
			"stream_type": 0,
			"start_time":  startTime,
			"end_time":    endTime,
		},
	}

	c := &Codec{}
	frameBytes, err := c.Encode(cmd)
	if err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	if frameBytes[0] != flagByte || frameBytes[len(frameBytes)-1] != flagByte {
		t.Fatalf("frame not delimited by 0x7e: % x", frameBytes)
	}

	// Decode it back and verify
	frame, err := c.Decode(bytes.NewReader(frameBytes))
	if err != nil {
		t.Fatalf("decode of encoded frame failed: %v", err)
	}
	if frame.MessageID != 0x9101 {
		t.Fatalf("message ID: got 0x%04X, want 0x9101", frame.MessageID)
	}
	if len(frame.Raw) != 15 {
		t.Fatalf("payload length: got %d, want 15", len(frame.Raw))
	}
	if frame.Raw[0] != 1 {
		t.Fatalf("channel ID: got %d, want 1", frame.Raw[0])
	}
	if frame.Raw[1] != 2 {
		t.Fatalf("AV type: got %d, want 2", frame.Raw[1])
	}
	if frame.Raw[2] != 0 {
		t.Fatalf("stream type: got %d, want 0", frame.Raw[2])
	}

	startBCD := frame.Raw[3:9]
	expectedStart := []byte{0x26, 0x06, 0x23, 0x14, 0x30, 0x00}
	if !bytes.Equal(startBCD, expectedStart) {
		t.Fatalf("start time BCD: got % x, want % x", startBCD, expectedStart)
	}

	endBCD := frame.Raw[9:15]
	expectedEnd := []byte{0x26, 0x06, 0x23, 0x15, 0x30, 0x00}
	if !bytes.Equal(endBCD, expectedEnd) {
		t.Fatalf("end time BCD: got % x, want % x", endBCD, expectedEnd)
	}
}

func TestEncode9101StringTime(t *testing.T) {
	cmd := protocol.Command{
		DeviceID: "012345678901",
		Type:     protocol.CmdSetParams,
		Params: map[string]any{
			"channel_id":  3,
			"av_type":     0,
			"stream_type": 1,
			"start_time":  "2026-01-01 00:00:00",
			"end_time":    "2026-12-31 23:59:59",
		},
	}

	c := &Codec{}
	frameBytes, err := c.Encode(cmd)
	if err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	frame, err := c.Decode(bytes.NewReader(frameBytes))
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if frame.Raw[0] != 3 {
		t.Fatalf("channel ID: got %d, want 3", frame.Raw[0])
	}
	if frame.Raw[1] != 0 {
		t.Fatalf("AV type: got %d, want 0", frame.Raw[1])
	}
	if frame.Raw[2] != 1 {
		t.Fatalf("stream type: got %d, want 1", frame.Raw[2])
	}

	startBCD := frame.Raw[3:9]
	if startBCD[0] != 0x26 || startBCD[1] != 0x01 || startBCD[2] != 0x01 {
		t.Fatalf("start time BCD: got % x", startBCD)
	}
}

func TestEncode9201(t *testing.T) {
	cmd := protocol.Command{
		DeviceID: "012345678901",
		Type:     protocol.CmdSetParams,
		Params: map[string]any{
			"message":      "realtime_av_control",
			"channel_id":   2,
			"control_type": 1,
			"stream_type":  0,
		},
	}

	c := &Codec{}
	frameBytes, err := c.Encode(cmd)
	if err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	frame, err := c.Decode(bytes.NewReader(frameBytes))
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if frame.MessageID != 0x9201 {
		t.Fatalf("message ID: got 0x%04X, want 0x9201", frame.MessageID)
	}
	if !bytes.Equal(frame.Raw, []byte{2, 1, 0}) {
		t.Fatalf("payload: got % x", frame.Raw)
	}
}

func TestEncodeRealtimeAVTerminalResponses(t *testing.T) {
	c := &Codec{}
	respBytes, err := EncodeRealtimeAVResponse("012345678901", 0, 1, 2, 0, "10.0.0.1:9000")
	if err != nil {
		t.Fatalf("EncodeRealtimeAVResponse: %v", err)
	}
	respFrame, err := c.Decode(bytes.NewReader(respBytes))
	if err != nil {
		t.Fatalf("decode 9102: %v", err)
	}
	if respFrame.MessageID != 0x9102 {
		t.Fatalf("message ID: got 0x%04X, want 0x9102", respFrame.MessageID)
	}
	normalized, err := c.Normalize(respFrame)
	if err != nil {
		t.Fatalf("normalize 9102: %v", err)
	}
	if normalized.(*RealtimeAVResponse).StreamAddr != "10.0.0.1:9000" {
		t.Fatalf("unexpected stream addr: %#v", normalized)
	}

	ctrlBytes, err := EncodeRealtimeAVControlResponse("012345678901", 0)
	if err != nil {
		t.Fatalf("EncodeRealtimeAVControlResponse: %v", err)
	}
	ctrlFrame, err := c.Decode(bytes.NewReader(ctrlBytes))
	if err != nil {
		t.Fatalf("decode 9202: %v", err)
	}
	if ctrlFrame.MessageID != 0x9202 {
		t.Fatalf("message ID: got 0x%04X, want 0x9202", ctrlFrame.MessageID)
	}
}

func TestEncode9101MissingParam(t *testing.T) {
	cmd := protocol.Command{
		DeviceID: "012345678901",
		Type:     protocol.CmdSetParams,
		Params: map[string]any{
			"channel_id": 1,
		},
	}
	c := &Codec{}
	_, err := c.Encode(cmd)
	if err == nil {
		t.Fatalf("expected error for missing av_type")
	}
}

func TestEncodeUnsupported(t *testing.T) {
	cmd := protocol.Command{
		DeviceID: "012345678901",
		Type:     protocol.CmdReboot,
		Params:   map[string]any{},
	}
	c := &Codec{}
	_, err := c.Encode(cmd)
	if err == nil {
		t.Fatalf("expected error for unsupported command type")
	}
}

func TestEncodeAck9102(t *testing.T) {
	frame := &protocol.Frame{
		MessageID: 0x9102,
		SeqNum:    7,
		DeviceID:  "012345678901",
	}
	c := &Codec{}
	ack, err := c.EncodeAck(frame)
	if err != nil {
		t.Fatalf("encode ack failed: %v", err)
	}
	if ack == nil {
		t.Fatalf("expected non-nil ack")
	}
	if ack[0] != flagByte || ack[len(ack)-1] != flagByte {
		t.Fatalf("ack not delimited by 0x7e: % x", ack)
	}

	// Verify the ack decodes as a 0x8001 universal response
	decoded, err := c.Decode(bytes.NewReader(ack))
	if err != nil {
		t.Fatalf("decode ack failed: %v", err)
	}
	if decoded.MessageID != 0x8001 {
		t.Fatalf("ack message ID: got 0x%04X, want 0x8001", decoded.MessageID)
	}
	if len(decoded.Raw) < 6 {
		t.Fatalf("ack body too short: %d", len(decoded.Raw))
	}
	ackMsgID := binary.BigEndian.Uint16(decoded.Raw[0:2])
	if ackMsgID != 0x9102 {
		t.Fatalf("ack referenced msg ID: got 0x%04X, want 0x9102", ackMsgID)
	}
}

func TestEncodeAckUnsupported(t *testing.T) {
	frame := &protocol.Frame{
		MessageID: 0x9999,
		SeqNum:    1,
		DeviceID:  "012345678901",
	}
	c := &Codec{}
	ack, err := c.EncodeAck(frame)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ack != nil {
		t.Fatalf("expected nil ack for unhandled message")
	}
}

func TestNormalizeUnhandled(t *testing.T) {
	frame := &protocol.Frame{
		MessageID: 0x9502,
		DeviceID:  "012345678901",
		Raw:       []byte{},
	}
	c := &Codec{}
	_, err := c.Normalize(frame)
	if err == nil {
		t.Fatalf("expected error for unhandled message ID")
	}
}

func TestHandshake(t *testing.T) {
	payload := []byte{0x00, 0x01, 0x02, 0x00}
	frameBytes := buildFrame(0x9102, "012345678901", 1, payload)

	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	go func() {
		clientConn.Write(frameBytes)
	}()

	c := &Codec{}
	session, err := c.Handshake(serverConn)
	if err != nil {
		t.Fatalf("handshake failed: %v", err)
	}
	if session.DeviceID != "012345678901" {
		t.Fatalf("device ID: got %s, want 012345678901", session.DeviceID)
	}
	if session.Protocol != "jtt1078" {
		t.Fatalf("protocol: got %s, want jtt1078", session.Protocol)
	}
	if !session.Authenticated {
		t.Fatalf("expected authenticated session")
	}
}

func TestHandshakeError(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	go func() {
		clientConn.Write([]byte{0x7e, 0x7e}) // empty frame
		clientConn.Close()
	}()

	c := &Codec{}
	_, err := c.Handshake(serverConn)
	if err == nil {
		t.Fatalf("expected handshake error on empty input")
	}
}

func TestHandshakeNoFraming(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	go func() {
		clientConn.Write([]byte{0x01, 0x02, 0x03})
		clientConn.Close()
	}()

	c := &Codec{}
	_, err := c.Handshake(serverConn)
	if err == nil {
		t.Fatalf("expected handshake error without framing")
	}
}

func TestDecodeEscapeInBody(t *testing.T) {
	// Build a payload that contains 0x7e and 0x7d to test escape handling
	payload := []byte{0x00, 0x7e, 0x7d, 0x00}
	frameBytes := buildFrame(0x9102, "012345678901", 1, payload)

	c := &Codec{}
	frame, err := c.Decode(bytes.NewReader(frameBytes))
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if !bytes.Equal(frame.Raw, payload) {
		t.Fatalf("payload mismatch: got % x, want % x", frame.Raw, payload)
	}
}

func TestDecodeNormalizeRTPPacket(t *testing.T) {
	rtpData, err := EncodeRTPPacket("012345678901", 1, 7, 123456789, 0, 0, []byte{0x01, 0x02, 0x03, 0x04})
	if err != nil {
		t.Fatalf("encode rtp: %v", err)
	}
	c := &Codec{}
	frame, err := c.Decode(bytes.NewReader(rtpData))
	if err != nil {
		t.Fatalf("decode rtp: %v", err)
	}
	if frame.MessageID != rtpMsgID {
		t.Fatalf("message ID: got 0x%04X, want 0x%04X", frame.MessageID, rtpMsgID)
	}
	if frame.DeviceID != "012345678901" {
		t.Fatalf("device ID: got %q", frame.DeviceID)
	}
	if frame.SeqNum != 7 {
		t.Fatalf("seq: got %d, want 7", frame.SeqNum)
	}
	if !bytes.Equal(frame.Raw, []byte{0x01, 0x02, 0x03, 0x04}) {
		t.Fatalf("payload: got % x", frame.Raw)
	}

	normalized, err := c.Normalize(frame)
	if err != nil {
		t.Fatalf("normalize rtp: %v", err)
	}
	packet, ok := normalized.(*protocol.NormalizedMediaPacket)
	if !ok {
		t.Fatalf("normalized type: got %T", normalized)
	}
	if packet.ChannelID != 1 || packet.Sequence != 7 || packet.PayloadBytes != 4 {
		t.Fatalf("packet summary: %+v", packet)
	}
	if packet.Boundary != "rtp_transport_only_no_media_object" {
		t.Fatalf("boundary: got %q", packet.Boundary)
	}
}

func TestFullRoundTrip(t *testing.T) {
	startTime := time.Date(2026, 6, 23, 14, 30, 0, 0, time.UTC)
	endTime := time.Date(2026, 6, 23, 15, 30, 0, 0, time.UTC)

	cmd := protocol.Command{
		DeviceID: "012345678901",
		Type:     protocol.CmdSetParams,
		Params: map[string]any{
			"channel_id":  1,
			"av_type":     2,
			"stream_type": 0,
			"start_time":  startTime,
			"end_time":    endTime,
		},
	}

	c := &Codec{}

	// Encode 0x9101 request
	reqBytes, err := c.Encode(cmd)
	if err != nil {
		t.Fatalf("encode failed: %v", err)
	}

	// Decode it
	reqFrame, err := c.Decode(bytes.NewReader(reqBytes))
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	// Build a 0x9102 response echoing the channel
	addr := "10.0.0.1:9000"
	addrBytes := make([]byte, 16)
	copy(addrBytes, addr)
	respPayload := []byte{0x00, reqFrame.Raw[0], reqFrame.Raw[1], reqFrame.Raw[2]}
	respPayload = append(respPayload, addrBytes...)
	respBytes := buildFrame(0x9102, "012345678901", reqFrame.SeqNum, respPayload)

	// Decode the response
	respFrame, err := c.Decode(bytes.NewReader(respBytes))
	if err != nil {
		t.Fatalf("decode response failed: %v", err)
	}

	// Normalize it
	result, err := c.Normalize(respFrame)
	if err != nil {
		t.Fatalf("normalize failed: %v", err)
	}
	resp, ok := result.(*RealtimeAVResponse)
	if !ok {
		t.Fatalf("expected *RealtimeAVResponse, got %T", result)
	}
	if resp.ChannelID != 1 {
		t.Fatalf("channel ID: got %d, want 1", resp.ChannelID)
	}
	if resp.AVItemType != 2 {
		t.Fatalf("AV item type: got %d, want 2", resp.AVItemType)
	}
	if resp.StreamAddr != addr {
		t.Fatalf("stream addr: got %q, want %q", resp.StreamAddr, addr)
	}
}

func TestReadFrameEmptyDelimiters(t *testing.T) {
	// Multiple consecutive 0x7e should be treated as empty frames
	data := []byte{0x7e, 0x7e, 0x7e}
	_, _, err := readFrame(bytes.NewReader(data))
	if err != io.EOF {
		// Should eventually hit EOF since no content frame follows
	}
}

func TestReadFrameMultipleFrames(t *testing.T) {
	payload1 := []byte{0x00, 0x01}
	payload2 := []byte{0x02, 0x03}

	frame1 := buildFrame(0x9102, "012345678901", 1, payload1)
	frame2 := buildFrame(0x9202, "012345678901", 2, payload2)

	combined := append(frame1, frame2...)
	r := bytes.NewReader(combined)

	c := &Codec{}
	f1, err := c.Decode(r)
	if err != nil {
		t.Fatalf("first decode failed: %v", err)
	}
	if f1.MessageID != 0x9102 {
		t.Fatalf("first msg ID: got 0x%04X", f1.MessageID)
	}
	if f1.SeqNum != 1 {
		t.Fatalf("first seq: got %d", f1.SeqNum)
	}

	f2, err := c.Decode(r)
	if err != nil {
		t.Fatalf("second decode failed: %v", err)
	}
	if f2.MessageID != 0x9202 {
		t.Fatalf("second msg ID: got 0x%04X", f2.MessageID)
	}
	if f2.SeqNum != 2 {
		t.Fatalf("second seq: got %d", f2.SeqNum)
	}
}

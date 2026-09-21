package jtt808

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/credential"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

const (
	portJTT808           = 7611
	heartbeatSec         = 60
	flagByte             = 0x7e
	escapeByte           = 0x7d
	bodyLengthMask       = 0x03ff
	encryptionMask       = 0x1c00
	subpackageFlag       = 0x2000
	versionFlag          = 0x4000
	legacyPhoneBytes     = 6
	versionedPhoneBytes  = 10
	maxEscapedFrameBytes = 4096
)

func init() {
	protocol.Register(&Codec{})
}

// Codec implements protocol.Codec for JT/T 808.
type Codec struct {
	CredentialStore    credential.Store
	TenantID           string
	RegistrationMode   string
	CredentialTTL      time.Duration
	CredentialCapacity int
}

// HeaderMetadata records wire-header details that are not part of the shared
// protocol.Frame fields. A versioned header can be decoded for diagnostics,
// while the 2019 registration/authentication handshake remains unsupported.
type HeaderMetadata struct {
	BodyProperties  uint16
	ProtocolVersion byte
	Versioned       bool
	Packetized      bool
}

func (c *Codec) Name() string                             { return "jtt808" }
func (c *Codec) Port() int                                { return portJTT808 }
func (c *Codec) HeartbeatInterval() time.Duration         { return heartbeatSec * time.Second }
func (c *Codec) NormalizeIdentity(identity string) string { return normalizeObservedDeviceID(identity) }

// Handshake reads the 0x0100 registration and 0x0102 authentication messages,
// responds, and returns the authenticated device session.
func (c *Codec) Handshake(conn net.Conn) (*protocol.DeviceSession, error) {
	return c.HandshakeContext(context.Background(), conn)
}

func (c *Codec) HandshakeContext(ctx context.Context, conn net.Conn) (*protocol.DeviceSession, error) {
	reader := io.Reader(conn)
	first, err := c.Decode(reader)
	if err != nil {
		return nil, fmt.Errorf("read handshake: %w", err)
	}
	if headerMetadata(first).Versioned {
		return nil, fmt.Errorf("JT/T 808-2019 registration handshake is not supported")
	}
	if c.CredentialStore == nil {
		return nil, fmt.Errorf("JT/T 808 credential store is required")
	}
	switch first.MessageID {
	case 0x0100:
		return c.registerAndAuthenticate(ctx, conn, reader, first)
	case 0x0102:
		return c.authenticate(ctx, conn, first, "")
	default:
		return nil, fmt.Errorf("expected 0x0100 or 0x0102, got 0x%04X", first.MessageID)
	}
}

func (c *Codec) registerAndAuthenticate(ctx context.Context, conn net.Conn, reader io.Reader, regFrame *protocol.Frame) (*protocol.DeviceSession, error) {
	if c.RegistrationMode != "open" {
		return nil, fmt.Errorf("JT/T 808 registration is disabled")
	}
	imei, phone := parseRegistration(regFrame)
	identity := c.NormalizeIdentity(phone)
	token, digest, err := newCredential()
	if err != nil {
		return nil, fmt.Errorf("generate credential: %w", err)
	}
	err = c.CredentialStore.Create(ctx, c.scope(identity), digest, c.CredentialTTL, c.CredentialCapacity)
	if err != nil {
		if errors.Is(err, credential.ErrExists) {
			if writeErr := writeFrame(conn, buildRegistrationAck(regFrame.SeqNum, phone, 3, "")); writeErr != nil {
				return nil, writeErr
			}
			return nil, credential.ErrExists
		}
		return nil, fmt.Errorf("store registration credential: %w", err)
	}
	if err := writeFrame(conn, buildRegistrationAck(regFrame.SeqNum, phone, 0, token)); err != nil {
		return nil, fmt.Errorf("write registration response: %w", err)
	}
	authFrame, err := c.Decode(reader)
	if err != nil {
		return nil, fmt.Errorf("read auth: %w", err)
	}
	if authFrame.MessageID != 0x0102 {
		return nil, fmt.Errorf("expected 0x0102, got 0x%04X", authFrame.MessageID)
	}
	if headerMetadata(authFrame).Versioned {
		return nil, fmt.Errorf("JT/T 808-2019 authentication handshake is not supported")
	}
	if c.NormalizeIdentity(authFrame.DeviceID) != identity {
		_ = writeFrame(conn, buildUniversalAck(authFrame.SeqNum, authFrame.DeviceID, 0x0102, 1))
		return nil, fmt.Errorf("authentication identity mismatch: registration=%s authentication=%s", regFrame.DeviceID, authFrame.DeviceID)
	}
	return c.authenticate(ctx, conn, authFrame, imei)
}

func (c *Codec) authenticate(ctx context.Context, conn net.Conn, authFrame *protocol.Frame, imei string) (*protocol.DeviceSession, error) {
	if authFrame.MessageID != 0x0102 {
		return nil, fmt.Errorf("expected 0x0102, got 0x%04X", authFrame.MessageID)
	}
	if headerMetadata(authFrame).Versioned {
		return nil, fmt.Errorf("JT/T 808-2019 authentication handshake is not supported")
	}
	identity := c.NormalizeIdentity(authFrame.DeviceID)
	want, lookupErr := c.CredentialStore.Lookup(ctx, c.scope(identity))
	provided := sha256.Sum256(authFrame.Raw)
	if lookupErr != nil || len(want) != sha256.Size || subtle.ConstantTimeCompare(provided[:], want) != 1 {
		if err := writeFrame(conn, buildUniversalAck(authFrame.SeqNum, authFrame.DeviceID, 0x0102, 1)); err != nil {
			return nil, err
		}
		if lookupErr != nil && !errors.Is(lookupErr, credential.ErrNotFound) {
			return nil, fmt.Errorf("lookup authentication credential: %w", lookupErr)
		}
		return nil, errors.New("authentication failed")
	}
	if err := writeFrame(conn, buildUniversalAck(authFrame.SeqNum, authFrame.DeviceID, 0x0102, 0)); err != nil {
		return nil, err
	}
	return &protocol.DeviceSession{
		DeviceID:      identity,
		IMEI:          imei,
		Protocol:      c.Name(),
		Conn:          conn,
		ConnectedAt:   time.Now(),
		LastSeen:      time.Now(),
		Authenticated: true,
	}, nil
}

func (c *Codec) scope(identity string) credential.Scope {
	return credential.Scope{TenantID: c.TenantID, Protocol: c.Name(), Identity: identity}
}

func newCredential() (string, []byte, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	digest := sha256.Sum256([]byte(token))
	return token, digest[:], nil
}

func writeFrame(conn net.Conn, data []byte) error {
	for len(data) > 0 {
		n, err := conn.Write(data)
		if err != nil {
			return err
		}
		data = data[n:]
	}
	return nil
}

// Decode reads one complete JT/T 808 frame delimited by 0x7e.
// It handles escape sequences and verifies the checksum.
func (c *Codec) Decode(reader io.Reader) (*protocol.Frame, error) {
	raw, err := readFrame(reader)
	if err != nil {
		return nil, err
	}
	body, err := unescape(raw)
	if err != nil {
		return nil, err
	}
	if len(body) < 13 {
		return nil, fmt.Errorf("frame too short for header: %d bytes", len(body))
	}

	msgID := binary.BigEndian.Uint16(body[0:2])
	bodyProps := binary.BigEndian.Uint16(body[2:4])
	bodyLen := int(bodyProps & bodyLengthMask)
	encryptionType := (bodyProps & encryptionMask) >> 10
	if encryptionType != 0 {
		return nil, fmt.Errorf("encrypted frame is unsupported: encryption type %d", encryptionType)
	}

	metadata := HeaderMetadata{BodyProperties: bodyProps}
	phoneStart := 4
	phoneLen := legacyPhoneBytes
	if bodyProps&versionFlag != 0 {
		metadata.Versioned = true
		metadata.ProtocolVersion = body[4]
		phoneStart = 5
		phoneLen = versionedPhoneBytes
	}
	phoneEnd := phoneStart + phoneLen
	headerEnd := phoneEnd + 2
	if len(body) < headerEnd+1 {
		return nil, fmt.Errorf("frame too short for %s header: %d bytes", headerVariant(metadata), len(body))
	}
	phone, err := bcdPhoneToString(body[phoneStart:phoneEnd])
	if err != nil {
		return nil, fmt.Errorf("invalid terminal identity BCD: %w", err)
	}

	seqStart := phoneEnd
	seqNum := binary.BigEndian.Uint16(body[seqStart : seqStart+2])

	payloadStart := headerEnd
	if bodyProps&subpackageFlag != 0 {
		metadata.Packetized = true
		if len(body) < payloadStart+4+1 {
			return nil, fmt.Errorf("packetized frame missing package metadata")
		}
		totalPackages := binary.BigEndian.Uint16(body[payloadStart : payloadStart+2])
		packageNumber := binary.BigEndian.Uint16(body[payloadStart+2 : payloadStart+4])
		return nil, fmt.Errorf("packetized frame is unsupported: package %d of %d", packageNumber, totalPackages)
	}

	payloadEnd := payloadStart + bodyLen
	if payloadEnd+1 != len(body) {
		return nil, fmt.Errorf("body length mismatch: declared %d bytes, frame contains %d", bodyLen, len(body)-payloadStart-1)
	}

	// Verify checksum (XOR of all bytes from msgID to last body byte)
	checksum := byte(0)
	for i := 0; i < payloadEnd; i++ {
		checksum ^= body[i]
	}
	if checksum != body[payloadEnd] {
		return nil, fmt.Errorf("checksum mismatch: expected 0x%02X, got 0x%02X", checksum, body[payloadEnd])
	}

	payload := body[payloadStart:payloadEnd]

	return &protocol.Frame{
		MessageID:  msgID,
		SeqNum:     seqNum,
		DeviceID:   phone,
		Raw:        payload,
		Payload:    metadata,
		ReceivedAt: time.Now(),
	}, nil
}

func headerMetadata(frame *protocol.Frame) HeaderMetadata {
	metadata, _ := frame.Payload.(HeaderMetadata)
	return metadata
}

func headerVariant(metadata HeaderMetadata) string {
	if metadata.Versioned {
		return "2019 versioned"
	}
	return "legacy"
}

// Encode serializes a command into JT/T 808 wire format.
func (c *Codec) Encode(cmd protocol.Command) ([]byte, error) {
	var msgID uint16
	switch cmd.Type {
	case protocol.CmdSetParams:
		msgID = 0x8103
	case protocol.CmdQueryParams:
		msgID = 0x8104
	case protocol.CmdReboot:
		msgID = 0x8105
	case protocol.CmdPositionQuery:
		msgID = 0x8201
	case protocol.CmdAlarmConfirm:
		msgID = 0x8203
	default:
		return nil, fmt.Errorf("unsupported command type: %d", cmd.Type)
	}

	phone, err := stringToBCDPhone(cmd.DeviceID)
	if err != nil {
		return nil, err
	}

	body, err := encodeCommandBody(cmd)
	if err != nil {
		return nil, err
	}

	header := buildHeader(msgID, phone, body, 0)
	frame := append(header, body...)
	checksum := xorChecksum(frame)
	frame = append(frame, checksum)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...), nil
}

// Normalize converts a decoded frame into a normalized type.
func (c *Codec) Normalize(frame *protocol.Frame) (any, error) {
	switch frame.MessageID {
	case 0x0200, 0x0201:
		return parseLocationReport(frame)
	case 0x0001:
		return parseUniversalResponse(frame)
	case 0x0002, 0x0104:
		return nil, nil // heartbeat or terminal parameter query response
	default:
		return nil, fmt.Errorf("unhandled message ID: 0x%04X", frame.MessageID)
	}
}

// EncodeAck encodes a universal response (0x8001) for the given frame.
func (c *Codec) EncodeAck(frame *protocol.Frame) ([]byte, error) {
	switch frame.MessageID {
	case 0x0200, 0x0201, 0x0002:
		if headerMetadata(frame).Versioned {
			return nil, fmt.Errorf("JT/T 808-2019 acknowledgment encoding is not supported")
		}
		return buildUniversalAck(frame.SeqNum, frame.DeviceID, frame.MessageID, 0), nil
	default:
		return nil, nil
	}
}

// --- frame helpers ---

func readFrame(reader io.Reader) ([]byte, error) {
	buf := make([]byte, 0, 256)
	one := make([]byte, 1)
	started := false

	for {
		_, err := reader.Read(one)
		if err != nil {
			return nil, err
		}
		if one[0] == flagByte {
			if !started {
				started = true
				continue
			}
			// End of frame
			if len(buf) == 0 {
				continue // empty frame, skip
			}
			return buf, nil
		}
		if started {
			buf = append(buf, one[0])
			if len(buf) > maxEscapedFrameBytes {
				return nil, fmt.Errorf("frame exceeds %d escaped bytes", maxEscapedFrameBytes)
			}
		}
	}
}

func unescape(data []byte) ([]byte, error) {
	out := make([]byte, 0, len(data))
	for i := 0; i < len(data); i++ {
		if data[i] != escapeByte {
			out = append(out, data[i])
			continue
		}
		if i+1 >= len(data) {
			return nil, fmt.Errorf("truncated escape sequence")
		}
		switch data[i+1] {
		case 0x01:
			out = append(out, escapeByte)
		case 0x02:
			out = append(out, flagByte)
		default:
			return nil, fmt.Errorf("invalid escape sequence: 0x%02X 0x%02X", escapeByte, data[i+1])
		}
		i++
	}
	return out, nil
}

func escape(data []byte) []byte {
	out := make([]byte, 0, len(data))
	for _, b := range data {
		if b == flagByte {
			out = append(out, escapeByte, 0x02)
		} else if b == escapeByte {
			out = append(out, escapeByte, 0x01)
		} else {
			out = append(out, b)
		}
	}
	return out
}

func xorChecksum(data []byte) byte {
	var cs byte
	for _, b := range data {
		cs ^= b
	}
	return cs
}

func buildHeader(msgID uint16, phone []byte, body []byte, seqNum uint16) []byte {
	bodyLen := len(body)
	bodyProps := uint16(bodyLen & 0x03FF)
	header := make([]byte, 0, 4+len(phone)+2)
	header = binary.BigEndian.AppendUint16(header, msgID)
	header = binary.BigEndian.AppendUint16(header, bodyProps)
	header = append(header, phone...)
	header = binary.BigEndian.AppendUint16(header, seqNum)
	return header
}

func buildUniversalAck(seqNum uint16, phone string, ackMsgID uint16, result uint16) []byte {
	bcd, _ := stringToBCDPhone(phone)
	body := make([]byte, 5)
	binary.BigEndian.PutUint16(body[0:2], seqNum)
	binary.BigEndian.PutUint16(body[2:4], ackMsgID)
	body[4] = byte(result)
	header := buildHeader(0x8001, bcd, body, 0)
	frame := append(header, body...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...)
}

func buildRegistrationAck(seqNum uint16, phone string, result byte, authToken string) []byte {
	bcd, _ := stringToBCDPhone(phone)
	// 0x8100 body: response sequence + result + authentication code on success.
	body := binary.BigEndian.AppendUint16(nil, seqNum)
	body = append(body, result)
	if result == 0 {
		body = append(body, []byte(authToken)...)
	}
	header := buildHeader(0x8100, bcd, body, nextSeqNum())
	frame := append(header, body...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...)
}

func parseRegistration(frame *protocol.Frame) (imei, phone string) {
	// 0x0100 body: city(2) + manufacturer(5) + terminalModel(8) + terminalID(7) + plateColor(1) + plate(n)
	if len(frame.Raw) < 23 {
		return "", frame.DeviceID
	}
	// IMEI is typically derived from terminal ID or the phone number
	return frame.DeviceID, frame.DeviceID
}

func stringToBCDPhone(s string) ([]byte, error) {
	if s == "" {
		return nil, fmt.Errorf("phone is empty")
	}
	if len(s) > 12 {
		return nil, fmt.Errorf("phone too long: %s", s)
	}
	for _, digit := range s {
		if digit < '0' || digit > '9' {
			return nil, fmt.Errorf("phone contains non-decimal digit: %q", digit)
		}
	}
	padded := s
	for len(padded) < 12 {
		padded = "0" + padded
	}
	bcd := make([]byte, 6)
	for i := 0; i < 6; i++ {
		hi := padded[i*2] - '0'
		lo := padded[i*2+1] - '0'
		bcd[i] = (hi << 4) | lo
	}
	return bcd, nil
}

func bcdPhoneToString(bcd []byte) (string, error) {
	digits := make([]byte, len(bcd)*2)
	for i, b := range bcd {
		hi := (b >> 4) & 0x0F
		lo := b & 0x0F
		if hi > 9 || lo > 9 {
			return "", fmt.Errorf("byte %d contains non-decimal nibble 0x%02X", i, b)
		}
		digits[i*2] = hi + '0'
		digits[i*2+1] = lo + '0'
	}
	return string(digits), nil
}

func parseLocationReport(frame *protocol.Frame) (*protocol.NormalizedTelemetry, error) {
	body := frame.Raw
	if len(body) < 28 {
		return nil, fmt.Errorf("location body too short: %d", len(body))
	}
	r := bytes.NewReader(body)

	var alarmFlag, status uint32
	var lat, lng uint32
	var altitude uint16
	var speed uint16
	var heading uint16
	var timeBCD [6]byte

	if err := binary.Read(r, binary.BigEndian, &alarmFlag); err != nil {
		return nil, err
	}
	if err := binary.Read(r, binary.BigEndian, &status); err != nil {
		return nil, err
	}
	if err := binary.Read(r, binary.BigEndian, &lat); err != nil {
		return nil, err
	}
	if err := binary.Read(r, binary.BigEndian, &lng); err != nil {
		return nil, err
	}
	if err := binary.Read(r, binary.BigEndian, &altitude); err != nil {
		return nil, err
	}
	if err := binary.Read(r, binary.BigEndian, &speed); err != nil {
		return nil, err
	}
	if err := binary.Read(r, binary.BigEndian, &heading); err != nil {
		return nil, err
	}
	if _, err := r.Read(timeBCD[:]); err != nil {
		return nil, err
	}

	ts, err := parseBCDTime(timeBCD)
	if err != nil {
		return nil, err
	}

	telemetry := &protocol.NormalizedTelemetry{
		DeviceID:         frame.DeviceID,
		Protocol:         "jtt808",
		ObservedDeviceID: normalizeObservedDeviceID(frame.DeviceID),
		Timestamp:        ts,
		Latitude:         float64(lat) / 1e6,
		Longitude:        float64(lng) / 1e6,
		Altitude:         float64(altitude),
		Speed:            float64(speed) / 10,
		Heading:          float64(heading),
		Ignition:         status&0x01 != 0,
		Alarms:           parseAlarms(alarmFlag),
		RawProtocol:      "jtt808",
		ReceivedAt:       time.Now(),
	}

	// Parse optional附加信息 items for odometer, fuel, etc.
	parseOptionalItems(r, telemetry)

	return telemetry, nil
}

func normalizeObservedDeviceID(deviceID string) string {
	normalized := strings.TrimLeft(deviceID, "0")
	if normalized == "" {
		return deviceID
	}
	return normalized
}

func parseUniversalResponse(frame *protocol.Frame) (*protocol.Ack, error) {
	if len(frame.Raw) < 5 {
		return nil, fmt.Errorf("ack body too short: %d", len(frame.Raw))
	}
	seqNum := binary.BigEndian.Uint16(frame.Raw[0:2])
	ackMsgID := binary.BigEndian.Uint16(frame.Raw[2:4])
	result := uint16(frame.Raw[4])

	return &protocol.Ack{
		DeviceID:  frame.DeviceID,
		SeqNum:    seqNum,
		Success:   result == 0,
		ErrorCode: result,
		Detail:    fmt.Sprintf("ack for 0x%04X, result=%d", ackMsgID, result),
	}, nil
}

func parseBCDTime(bcd [6]byte) (time.Time, error) {
	// BCD: YY MM DD hh mm ss
	for i, value := range bcd {
		if value>>4 > 9 || value&0x0f > 9 {
			return time.Time{}, fmt.Errorf("invalid BCD time byte %d: 0x%02X", i, value)
		}
	}
	year := int(bcd[0]>>4)*10 + int(bcd[0]&0x0f) + 2000
	month := int(bcd[1]>>4)*10 + int(bcd[1]&0x0f)
	day := int(bcd[2]>>4)*10 + int(bcd[2]&0x0f)
	hour := int(bcd[3]>>4)*10 + int(bcd[3]&0x0f)
	minute := int(bcd[4]>>4)*10 + int(bcd[4]&0x0f)
	second := int(bcd[5]>>4)*10 + int(bcd[5]&0x0f)
	if month < 1 || month > 12 || day < 1 || day > 31 || hour > 23 || minute > 59 || second > 59 {
		return time.Time{}, fmt.Errorf("invalid BCD timestamp: %02d-%02d %02d:%02d:%02d", month, day, hour, minute, second)
	}
	ts := time.Date(year, time.Month(month), day, hour, minute, second, 0, time.UTC)
	if int(ts.Month()) != month || ts.Day() != day {
		return time.Time{}, fmt.Errorf("invalid BCD calendar date: %04d-%02d-%02d", year, month, day)
	}
	return ts, nil
}

func parseAlarms(alarmFlag uint32) []protocol.AlarmEvent {
	var alarms []protocol.AlarmEvent
	if alarmFlag&0x01 != 0 {
		alarms = append(alarms, protocol.AlarmEvent{Type: protocol.AlarmSOS, Severity: protocol.SeverityCritical})
	}
	if alarmFlag&0x02 != 0 {
		alarms = append(alarms, protocol.AlarmEvent{Type: protocol.AlarmOverspeed, Severity: protocol.SeverityWarning})
	}
	if alarmFlag&0x04 != 0 {
		alarms = append(alarms, protocol.AlarmEvent{Type: protocol.AlarmFatigueDriving, Severity: protocol.SeverityWarning})
	}
	if alarmFlag&0x08 != 0 {
		alarms = append(alarms, protocol.AlarmEvent{Type: protocol.AlarmPositioningFault, Severity: protocol.SeverityWarning})
	}
	if alarmFlag&0x20000000 != 0 {
		alarms = append(alarms, protocol.AlarmEvent{Type: protocol.AlarmVibration, Severity: protocol.SeverityWarning})
	}
	if alarmFlag&0x40000000 != 0 {
		alarms = append(alarms, protocol.AlarmEvent{Type: protocol.AlarmPowerOff, Severity: protocol.SeverityCritical})
	}
	return alarms
}

func parseOptionalItems(r *bytes.Reader, t *protocol.NormalizedTelemetry) {
	for r.Len() >= 2 {
		itemID, err := r.ReadByte()
		if err != nil {
			return
		}
		itemLen, err := r.ReadByte()
		if err != nil {
			return
		}
		if r.Len() < int(itemLen) {
			return
		}
		itemData := make([]byte, itemLen)
		if _, err := r.Read(itemData); err != nil {
			return
		}

		switch itemID {
		case 0x01:
			if itemLen >= 4 {
				t.Odometer = float64(binary.BigEndian.Uint32(itemData[:4])) / 10
			}
		case 0x02:
			if itemLen >= 2 {
				fuel := float64(binary.BigEndian.Uint16(itemData[:2]))
				t.FuelLevel = &fuel
			}
		case 0x03:
			if itemLen >= 2 {
				temp := float64(int16(binary.BigEndian.Uint16(itemData[:2])))
				t.Temperature = &temp
			}
		case 0x07:
			if itemLen >= 2 {
				t.Satellites = int(binary.BigEndian.Uint16(itemData[:2]))
			}
		}
	}
}

func encodeCommandBody(cmd protocol.Command) ([]byte, error) {
	switch cmd.Type {
	case protocol.CmdPositionQuery:
		return nil, nil
	case protocol.CmdReboot:
		return []byte{0x04}, nil
	case protocol.CmdAlarmConfirm:
		return []byte{0}, nil
	case protocol.CmdQueryParams:
		return nil, nil
	case protocol.CmdSetParams:
		return encodeSetParams(cmd.Params)
	default:
		return nil, fmt.Errorf("unsupported command type: %d", cmd.Type)
	}
}

func encodeSetParams(params map[string]any) ([]byte, error) {
	items, err := encodeParameterItems(params)
	if err != nil {
		return nil, err
	}
	body := []byte{byte(len(items))}
	for _, item := range items {
		body = append(body, item...)
	}
	return body, nil
}

func encodeParameterItems(params map[string]any) ([][]byte, error) {
	var items [][]byte
	for key, val := range params {
		id, ok := paramIDFromName(key)
		if !ok {
			continue
		}
		var item []byte
		item = binary.BigEndian.AppendUint32(item, id)
		switch v := val.(type) {
		case string:
			b := []byte(v)
			item = append(item, byte(len(b)))
			item = append(item, b...)
		case int:
			buf := make([]byte, 4)
			binary.BigEndian.PutUint32(buf, uint32(v))
			item = append(item, byte(4))
			item = append(item, buf...)
		case int32:
			buf := make([]byte, 4)
			binary.BigEndian.PutUint32(buf, uint32(v))
			item = append(item, byte(4))
			item = append(item, buf...)
		case int64:
			buf := make([]byte, 4)
			binary.BigEndian.PutUint32(buf, uint32(v))
			item = append(item, byte(4))
			item = append(item, buf...)
		case float64:
			if v != float64(uint32(v)) {
				return nil, fmt.Errorf("unsupported non-integer param value for %s", key)
			}
			buf := make([]byte, 4)
			binary.BigEndian.PutUint32(buf, uint32(v))
			item = append(item, byte(4))
			item = append(item, buf...)
		case uint32:
			buf := make([]byte, 4)
			binary.BigEndian.PutUint32(buf, v)
			item = append(item, byte(4))
			item = append(item, buf...)
		default:
			return nil, fmt.Errorf("unsupported param value type for %s", key)
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("no supported params")
	}
	return items, nil
}

func paramIDFromName(name string) (uint32, bool) {
	switch name {
	case "interval_seconds":
		return 0x0029, true
	case "heartbeat_interval":
		return 0x01, true
	case "tcp_timeout":
		return 0x02, true
	case "server_ip":
		return 0x03, true
	case "server_port":
		return 0x04, true
	case "apn":
		return 0x05, true
	default:
		return 0, false
	}
}

var seqCounter atomic.Uint32

func nextSeqNum() uint16 {
	return uint16(seqCounter.Add(1))
}

func EncodeTerminalUniversalResponse(phone string, seqNum uint16, ackMsgID uint16, result uint16) ([]byte, error) {
	bcd, err := stringToBCDPhone(phone)
	if err != nil {
		return nil, err
	}
	if result > 0xff {
		return nil, fmt.Errorf("terminal response result out of range: %d", result)
	}
	body := make([]byte, 5)
	binary.BigEndian.PutUint16(body[0:2], seqNum)
	binary.BigEndian.PutUint16(body[2:4], ackMsgID)
	body[4] = byte(result)
	header := buildHeader(0x0001, bcd, body, nextSeqNum())
	frame := append(header, body...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...), nil
}

func EncodeTerminalParameterQueryResponse(phone string, seqNum uint16, params map[string]any) ([]byte, error) {
	bcd, err := stringToBCDPhone(phone)
	if err != nil {
		return nil, err
	}
	var items [][]byte
	if len(params) > 0 {
		items, err = encodeParameterItems(params)
		if err != nil {
			return nil, err
		}
	}
	body := make([]byte, 0, 3)
	body = binary.BigEndian.AppendUint16(body, seqNum)
	body = append(body, byte(len(items)))
	for _, item := range items {
		body = append(body, item...)
	}
	header := buildHeader(0x0104, bcd, body, nextSeqNum())
	frame := append(header, body...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...), nil
}

type RegistrationOptions struct {
	ProvinceID        uint16
	CityID            uint16
	ManufacturerID    string
	TerminalModel     string
	TerminalID        string
	PlateColor        byte
	VehicleIdentifier string
}

func EncodeRegistration(phone string) ([]byte, error) {
	return EncodeRegistrationWithOptions(phone, RegistrationOptions{})
}

func EncodeRegistrationWithOptions(phone string, opts RegistrationOptions) ([]byte, error) {
	bcd, err := stringToBCDPhone(phone)
	if err != nil {
		return nil, err
	}
	opts = applyRegistrationDefaults(phone, opts)
	body := make([]byte, 0, 76)
	body = binary.BigEndian.AppendUint16(body, opts.ProvinceID)
	body = binary.BigEndian.AppendUint16(body, opts.CityID)
	body = appendFixedASCII(body, opts.ManufacturerID, 11)
	body = appendFixedASCII(body, opts.TerminalModel, 30)
	body = appendFixedASCII(body, opts.TerminalID, 30)
	body = append(body, opts.PlateColor)
	body = append(body, []byte(opts.VehicleIdentifier)...)

	header := buildHeader(0x0100, bcd, body, nextSeqNum())
	frame := append(header, body...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...), nil
}

func applyRegistrationDefaults(phone string, opts RegistrationOptions) RegistrationOptions {
	if opts.ManufacturerID == "" {
		opts.ManufacturerID = "OPENFMS"
	}
	if opts.TerminalModel == "" {
		opts.TerminalModel = "OPENFMS-MDVR-SIM"
	}
	if opts.TerminalID == "" {
		opts.TerminalID = phone
	}
	if opts.PlateColor == 0 {
		opts.PlateColor = 2
	}
	if opts.VehicleIdentifier == "" {
		opts.VehicleIdentifier = "SIM-" + phone
	}
	return opts
}

func appendFixedASCII(dst []byte, value string, size int) []byte {
	start := len(dst)
	dst = append(dst, make([]byte, size)...)
	copy(dst[start:start+size], []byte(value))
	return dst
}

func EncodeAuth(phone, authToken string) ([]byte, error) {
	bcd, err := stringToBCDPhone(phone)
	if err != nil {
		return nil, err
	}
	body := []byte(authToken)
	header := buildHeader(0x0102, bcd, body, nextSeqNum())
	frame := append(header, body...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...), nil
}

func EncodeLocationReport(phone string, lat, lng, speed, heading float64, altitude float64, ts time.Time) ([]byte, error) {
	return EncodeLocationReportWithOptions(phone, lat, lng, speed, heading, altitude, ts, LocationOptions{Status: 0x01})
}

type LocationOptions struct {
	AlarmFlag   uint32
	Status      uint32
	Odometer    *float64
	FuelLevel   *float64
	Temperature *float64
	Satellites  *int
}

func EncodeLocationReportWithOptions(phone string, lat, lng, speed, heading float64, altitude float64, ts time.Time, opts LocationOptions) ([]byte, error) {
	return encodeLocationMessage(0x0200, phone, lat, lng, speed, heading, altitude, ts, opts)
}

// EncodePositionQueryResponse encodes a 0x0201 response to a platform 0x8201 query.
func EncodePositionQueryResponse(phone string, lat, lng, speed, heading float64, altitude float64, ts time.Time, opts LocationOptions) ([]byte, error) {
	return encodeLocationMessage(0x0201, phone, lat, lng, speed, heading, altitude, ts, opts)
}

func encodeLocationMessage(messageID uint16, phone string, lat, lng, speed, heading float64, altitude float64, ts time.Time, opts LocationOptions) ([]byte, error) {
	bcd, err := stringToBCDPhone(phone)
	if err != nil {
		return nil, err
	}

	body := make([]byte, 28)
	binary.BigEndian.PutUint32(body[0:4], opts.AlarmFlag)
	binary.BigEndian.PutUint32(body[4:8], opts.Status)
	binary.BigEndian.PutUint32(body[8:12], uint32(lat*1e6))
	binary.BigEndian.PutUint32(body[12:16], uint32(lng*1e6))
	binary.BigEndian.PutUint16(body[16:18], uint16(altitude))
	binary.BigEndian.PutUint16(body[18:20], uint16(speed*10))
	binary.BigEndian.PutUint16(body[20:22], uint16(heading))
	body[22] = bcdByte(ts.Year() - 2000)
	body[23] = bcdByte(int(ts.Month()))
	body[24] = bcdByte(ts.Day())
	body[25] = bcdByte(ts.Hour())
	body[26] = bcdByte(ts.Minute())
	body[27] = bcdByte(ts.Second())
	body = appendLocationOptionalItems(body, opts)

	header := buildHeader(messageID, bcd, body, nextSeqNum())
	frame := append(header, body...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...), nil
}

func appendLocationOptionalItems(body []byte, opts LocationOptions) []byte {
	if opts.Odometer != nil {
		body = append(body, 0x01, 0x04)
		body = binary.BigEndian.AppendUint32(body, uint32(*opts.Odometer*10))
	}
	if opts.FuelLevel != nil {
		body = append(body, 0x02, 0x02)
		body = binary.BigEndian.AppendUint16(body, uint16(*opts.FuelLevel))
	}
	if opts.Temperature != nil {
		body = append(body, 0x03, 0x02)
		body = binary.BigEndian.AppendUint16(body, uint16(int16(*opts.Temperature)))
	}
	if opts.Satellites != nil {
		body = append(body, 0x07, 0x02)
		body = binary.BigEndian.AppendUint16(body, uint16(*opts.Satellites))
	}
	return body
}

func EncodeHeartbeat(phone string) ([]byte, error) {
	bcd, err := stringToBCDPhone(phone)
	if err != nil {
		return nil, err
	}
	header := buildHeader(0x0002, bcd, nil, nextSeqNum())
	frame := header
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...), nil
}

func bcdByte(n int) byte {
	return byte((n/10)<<4 | (n % 10))
}

func ReadAckFromConn(conn net.Conn) ([]byte, error) {
	buf := make([]byte, 1024)
	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return nil, err
	}
	n, err := conn.Read(buf)
	if err != nil {
		return nil, err
	}
	return buf[:n], nil
}

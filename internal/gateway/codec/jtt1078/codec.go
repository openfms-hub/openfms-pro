package jtt1078

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

const (
	portJTT1078   = 1078
	heartbeatSecs = 30

	flagByte      = 0x7e
	escapeByte    = 0x7d
	escapeFlipXor = 0x20

	msgRealtimeAVRequest  uint16 = 0x9101
	msgRealtimeAVResponse uint16 = 0x9102
	msgRealtimeAVControl  uint16 = 0x9201
	msgRealtimeAVCtrlResp uint16 = 0x9202
)

func init() {
	protocol.Register(&Codec{})
}

type Codec struct{}

func (c *Codec) Name() string                     { return "jtt1078" }
func (c *Codec) Port() int                        { return portJTT1078 }
func (c *Codec) HeartbeatInterval() time.Duration { return heartbeatSecs * time.Second }

func (c *Codec) Handshake(conn net.Conn) (*protocol.DeviceSession, error) {
	reader := io.Reader(conn)
	frame, err := c.Decode(reader)
	if err != nil {
		return nil, fmt.Errorf("jtt1078: handshake read: %w", err)
	}
	return &protocol.DeviceSession{
		DeviceID:      frame.DeviceID,
		Protocol:      c.Name(),
		Conn:          conn,
		ConnectedAt:   time.Now(),
		LastSeen:      time.Now(),
		Authenticated: true,
	}, nil
}

func (c *Codec) Decode(reader io.Reader) (*protocol.Frame, error) {
	raw, err := readFrame(reader)
	if err != nil {
		return nil, err
	}
	unescaped := unescape(raw)
	if len(unescaped) < 1 {
		return nil, fmt.Errorf("jtt1078: frame too short")
	}

	body := unescaped
	if body[len(body)-1] == flagByte {
		body = body[:len(body)-1]
	}

	if len(body) < 12 {
		return nil, fmt.Errorf("jtt1078: frame too short for header: %d bytes", len(body))
	}

	msgID := binary.BigEndian.Uint16(body[0:2])
	bodyProps := binary.BigEndian.Uint16(body[2:4])
	bodyLen := int(bodyProps & 0x03FF)
	isPacketized := bodyProps&0x2000 != 0

	phoneLen := 6
	if bodyProps&0x0400 != 0 {
		phoneLen = 12
	}
	phoneStart := 4
	phoneEnd := phoneStart + phoneLen
	phone := bcdPhoneToString(body[phoneStart:phoneEnd])

	seqStart := phoneEnd
	seqNum := binary.BigEndian.Uint16(body[seqStart : seqStart+2])

	payloadStart := seqStart + 2
	if isPacketized {
		payloadStart += 4
	}

	payloadEnd := payloadStart + bodyLen
	if payloadEnd+1 > len(body) {
		return nil, fmt.Errorf("jtt1078: body length mismatch: expected %d, have %d", payloadEnd+1, len(body))
	}

	checksum := byte(0)
	for i := 0; i < payloadEnd; i++ {
		checksum ^= body[i]
	}
	if checksum != body[payloadEnd] {
		return nil, fmt.Errorf("jtt1078: checksum mismatch: expected 0x%02X, got 0x%02X", checksum, body[payloadEnd])
	}

	payload := body[payloadStart:payloadEnd]

	return &protocol.Frame{
		MessageID:  msgID,
		SeqNum:     seqNum,
		DeviceID:   phone,
		Raw:        payload,
		ReceivedAt: time.Now(),
	}, nil
}

func (c *Codec) Encode(cmd protocol.Command) ([]byte, error) {
	switch cmd.Type {
	case protocol.CmdSetParams:
		if isRealtimeAVControlCommand(cmd.Params) {
			return encodeRealtimeAVControl(cmd)
		}
		return encodeRealtimeAVRequest(cmd)
	default:
		return nil, fmt.Errorf("jtt1078: unsupported command type: %d", cmd.Type)
	}
}

func (c *Codec) Normalize(frame *protocol.Frame) (any, error) {
	switch frame.MessageID {
	case msgRealtimeAVResponse:
		return parseRealtimeAVResponse(frame)
	case msgRealtimeAVCtrlResp:
		return parseRealtimeAVControlResponse(frame)
	default:
		return nil, fmt.Errorf("jtt1078: unhandled message ID: 0x%04X", frame.MessageID)
	}
}

func (c *Codec) EncodeAck(frame *protocol.Frame) ([]byte, error) {
	switch frame.MessageID {
	case msgRealtimeAVResponse, msgRealtimeAVCtrlResp:
		return buildUniversalAck(frame.SeqNum, frame.DeviceID, frame.MessageID, 0), nil
	default:
		return nil, nil
	}
}

// --- normalized types ---

type RealtimeAVResponse struct {
	DeviceID   string
	Result     int
	ChannelID  int
	AVItemType int
	StreamType int
	StreamAddr string
	ReceivedAt time.Time
}

type RealtimeAVControlResponse struct {
	DeviceID   string
	Result     int
	ReceivedAt time.Time
}

// --- message parsers ---

func parseRealtimeAVResponse(frame *protocol.Frame) (*RealtimeAVResponse, error) {
	body := frame.Raw
	if len(body) < 1 {
		return nil, fmt.Errorf("jtt1078: 0x9102 body too short: %d bytes", len(body))
	}

	resp := &RealtimeAVResponse{
		DeviceID:   frame.DeviceID,
		Result:     int(body[0]),
		ReceivedAt: time.Now(),
	}

	if resp.Result != 0 {
		return resp, nil
	}

	if len(body) < 4 {
		return nil, fmt.Errorf("jtt1078: 0x9102 success body too short: %d bytes", len(body))
	}
	resp.ChannelID = int(body[1])
	resp.AVItemType = int(body[2])
	resp.StreamType = int(body[3])

	if len(body) >= 4+16 {
		resp.StreamAddr = string(body[4 : 4+16])
		resp.StreamAddr = strings.TrimRight(resp.StreamAddr, "\x00")
	}

	return resp, nil
}

func parseRealtimeAVControlResponse(frame *protocol.Frame) (*RealtimeAVControlResponse, error) {
	body := frame.Raw
	if len(body) < 1 {
		return nil, fmt.Errorf("jtt1078: 0x9202 body too short: %d bytes", len(body))
	}
	return &RealtimeAVControlResponse{
		DeviceID:   frame.DeviceID,
		Result:     int(body[0]),
		ReceivedAt: time.Now(),
	}, nil
}

// --- encoders ---

func encodeRealtimeAVRequest(cmd protocol.Command) ([]byte, error) {
	channelID, err := paramUint8(cmd.Params, "channel_id")
	if err != nil {
		return nil, fmt.Errorf("jtt1078: 0x9101 channel_id: %w", err)
	}
	avType, err := paramUint8(cmd.Params, "av_type")
	if err != nil {
		return nil, fmt.Errorf("jtt1078: 0x9101 av_type: %w", err)
	}
	streamType, err := paramUint8(cmd.Params, "stream_type")
	if err != nil {
		return nil, fmt.Errorf("jtt1078: 0x9101 stream_type: %w", err)
	}

	startTime, err := paramTime(cmd.Params, "start_time")
	if err != nil {
		return nil, fmt.Errorf("jtt1078: 0x9101 start_time: %w", err)
	}
	endTime, err := paramTime(cmd.Params, "end_time")
	if err != nil {
		return nil, fmt.Errorf("jtt1078: 0x9101 end_time: %w", err)
	}

	body := make([]byte, 0, 15)
	body = append(body, channelID)
	body = append(body, avType)
	body = append(body, streamType)
	body = append(body, timeToBCD(startTime)...)
	body = append(body, timeToBCD(endTime)...)

	phone, err := stringToBCDPhone(cmd.DeviceID)
	if err != nil {
		return nil, err
	}

	header := buildHeader(msgRealtimeAVRequest, phone, body, 0)
	frame := append(header, body...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...), nil
}

func encodeRealtimeAVControl(cmd protocol.Command) ([]byte, error) {
	channelID, err := paramUint8(cmd.Params, "channel_id")
	if err != nil {
		return nil, fmt.Errorf("jtt1078: 0x9201 channel_id: %w", err)
	}
	controlType, err := paramUint8(cmd.Params, "control_type")
	if err != nil {
		return nil, fmt.Errorf("jtt1078: 0x9201 control_type: %w", err)
	}
	streamType, err := paramUint8(cmd.Params, "stream_type")
	if err != nil {
		return nil, fmt.Errorf("jtt1078: 0x9201 stream_type: %w", err)
	}

	body := []byte{channelID, controlType, streamType}
	phone, err := stringToBCDPhone(cmd.DeviceID)
	if err != nil {
		return nil, err
	}

	header := buildHeader(msgRealtimeAVControl, phone, body, 0)
	frame := append(header, body...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...), nil
}

func EncodeRealtimeAVResponse(phone string, result, channelID, avItemType, streamType byte, streamAddr string) ([]byte, error) {
	body := []byte{result}
	if result == 0 {
		addr := make([]byte, 16)
		copy(addr, []byte(streamAddr))
		body = append(body, channelID, avItemType, streamType)
		body = append(body, addr...)
	}
	return encodeTerminalFrame(msgRealtimeAVResponse, phone, body, nextSeqNum())
}

func EncodeRealtimeAVControlResponse(phone string, result byte) ([]byte, error) {
	return encodeTerminalFrame(msgRealtimeAVCtrlResp, phone, []byte{result}, nextSeqNum())
}

func encodeTerminalFrame(msgID uint16, phone string, body []byte, seqNum uint16) ([]byte, error) {
	bcd, err := stringToBCDPhone(phone)
	if err != nil {
		return nil, err
	}
	header := buildHeader(msgID, bcd, body, seqNum)
	frame := append(header, body...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...), nil
}

func isRealtimeAVControlCommand(params map[string]any) bool {
	if params == nil {
		return false
	}
	if _, ok := params["control_type"]; ok {
		return true
	}
	if message, ok := params["message"]; ok {
		return fmt.Sprint(message) == "realtime_av_control"
	}
	return false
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
			if len(buf) == 0 {
				continue
			}
			return append(buf, flagByte), nil
		}
		if started {
			buf = append(buf, one[0])
		}
	}
}

func unescape(data []byte) []byte {
	out := make([]byte, 0, len(data))
	for i := 0; i < len(data); i++ {
		if data[i] == escapeByte && i+1 < len(data) {
			out = append(out, data[i+1]^escapeFlipXor)
			i++
		} else {
			out = append(out, data[i])
		}
	}
	return out
}

func escape(data []byte) []byte {
	out := make([]byte, 0, len(data))
	for _, b := range data {
		if b == flagByte {
			out = append(out, escapeByte, flagByte^escapeFlipXor)
		} else if b == escapeByte {
			out = append(out, escapeByte, escapeByte^escapeFlipXor)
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
	body := make([]byte, 6)
	binary.BigEndian.PutUint16(body[0:2], ackMsgID)
	binary.BigEndian.PutUint16(body[2:4], seqNum)
	binary.BigEndian.PutUint16(body[4:6], result)
	header := buildHeader(0x8001, bcd, body, 0)
	frame := append(header, body...)
	cs := xorChecksum(frame)
	frame = append(frame, cs)
	escaped := escape(frame)
	return append([]byte{flagByte}, append(escaped, flagByte)...)
}

func stringToBCDPhone(s string) ([]byte, error) {
	if len(s) > 12 {
		return nil, fmt.Errorf("phone too long: %s", s)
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

func bcdPhoneToString(bcd []byte) string {
	digits := make([]byte, len(bcd)*2)
	for i, b := range bcd {
		hi := (b >> 4) & 0x0F
		lo := b & 0x0F
		digits[i*2] = hi + '0'
		digits[i*2+1] = lo + '0'
	}
	return string(digits)
}

var seqCounter uint16

func nextSeqNum() uint16 {
	seqCounter++
	return seqCounter
}

func timeToBCD(t time.Time) []byte {
	year := t.Year() % 100
	return []byte{
		byteToBCD(year),
		byteToBCD(int(t.Month())),
		byteToBCD(t.Day()),
		byteToBCD(t.Hour()),
		byteToBCD(t.Minute()),
		byteToBCD(t.Second()),
	}
}

func byteToBCD(v int) byte {
	return byte((v/10)<<4) | byte(v%10)
}

func parseBCDTime(bcd []byte) (time.Time, error) {
	if len(bcd) < 6 {
		return time.Time{}, fmt.Errorf("BCD time too short: %d", len(bcd))
	}
	year := bcdToInt(bcd[0]) + 2000
	month := bcdToInt(bcd[1])
	day := bcdToInt(bcd[2])
	hour := bcdToInt(bcd[3])
	minute := bcdToInt(bcd[4])
	second := bcdToInt(bcd[5])
	return time.Date(year, time.Month(month), day, hour, minute, second, 0, time.UTC), nil
}

func bcdToInt(b byte) int {
	return int(b>>4)*10 + int(b&0x0f)
}

// --- param helpers ---

func paramUint8(params map[string]any, key string) (byte, error) {
	v, ok := params[key]
	if !ok {
		return 0, fmt.Errorf("missing param: %s", key)
	}
	switch val := v.(type) {
	case int:
		return byte(val), nil
	case int64:
		return byte(val), nil
	case float64:
		return byte(val), nil
	case byte:
		return val, nil
	default:
		return 0, fmt.Errorf("param %s: unexpected type %T", key, v)
	}
}

func paramTime(params map[string]any, key string) (time.Time, error) {
	v, ok := params[key]
	if !ok {
		return time.Time{}, fmt.Errorf("missing param: %s", key)
	}
	switch val := v.(type) {
	case time.Time:
		return val, nil
	case string:
		return time.Parse("2006-01-02 15:04:05", val)
	default:
		return time.Time{}, fmt.Errorf("param %s: unexpected type %T", key, v)
	}
}

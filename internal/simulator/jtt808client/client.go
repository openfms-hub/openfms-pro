package jtt808client

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt808"
	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
	"github.com/openfms-hub/open-fms/internal/simulator/credentialfile"
)

const defaultHeartbeatInterval = 20 * time.Second

type CredentialCache interface {
	Load(context.Context, string) (string, error)
	Store(context.Context, string, string) error
	Delete(context.Context, string) error
}

type Event struct {
	OccurredAt            time.Time      `json:"occurred_at"`
	Direction             string         `json:"direction"`
	MessageID             string         `json:"message_id,omitempty"`
	Summary               string         `json:"summary"`
	Result                string         `json:"result"`
	LatencyMS             int64          `json:"latency_ms,omitempty"`
	Error                 string         `json:"error,omitempty"`
	ReportIntervalSeconds int            `json:"report_interval_seconds,omitempty"`
	TerminalParameters    map[string]any `json:"terminal_parameters,omitempty"`
}

type Options struct {
	Host              string
	Port              int
	Identity          string
	Registration      jtt808.RegistrationOptions
	AuthToken         string
	CredentialCache   CredentialCache
	ConnectTimeout    time.Duration
	AckTimeout        time.Duration
	HeartbeatInterval time.Duration
	ReportInterval    time.Duration
	OnEvent           func(Event)
}

type acknowledgment struct {
	messageID uint16
	success   bool
	result    uint16
}

type authenticationRejectedError struct {
	result byte
}

func (e *authenticationRejectedError) Error() string {
	return fmt.Sprintf("authentication rejected with result=%d", e.result)
}

type Session struct {
	conn              net.Conn
	identity          string
	registration      jtt808.RegistrationOptions
	ackTimeout        time.Duration
	heartbeatInterval time.Duration
	onEvent           func(Event)

	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}

	opMu      sync.Mutex
	writeMu   sync.Mutex
	stateMu   sync.RWMutex
	point     simulatorconfig.Point
	interval  time.Duration
	params    map[string]any
	heartbeat bool
	acks      chan acknowledgment
	closeOnce sync.Once
}

func Dial(parent context.Context, opts Options) (*Session, error) {
	if strings.TrimSpace(opts.Host) == "" {
		return nil, errors.New("gateway host is required")
	}
	if opts.Port <= 0 || opts.Port > 65535 {
		return nil, fmt.Errorf("invalid gateway port: %d", opts.Port)
	}
	if opts.ConnectTimeout <= 0 {
		opts.ConnectTimeout = 5 * time.Second
	}
	if opts.AckTimeout <= 0 {
		opts.AckTimeout = 3 * time.Second
	}
	if opts.HeartbeatInterval <= 0 {
		opts.HeartbeatInterval = defaultHeartbeatInterval
	}
	if opts.ReportInterval <= 0 {
		opts.ReportInterval = 5 * time.Second
	}
	address := net.JoinHostPort(opts.Host, fmt.Sprintf("%d", opts.Port))
	dialer := net.Dialer{Timeout: opts.ConnectTimeout}
	conn, err := dialer.DialContext(parent, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("connect %s: %w", address, err)
	}

	ctx, cancel := context.WithCancel(parent)
	s := &Session{
		conn:              conn,
		identity:          opts.Identity,
		registration:      opts.Registration,
		ackTimeout:        opts.AckTimeout,
		heartbeatInterval: opts.HeartbeatInterval,
		onEvent:           opts.OnEvent,
		ctx:               ctx,
		cancel:            cancel,
		done:              make(chan struct{}),
		acks:              make(chan acknowledgment, 32),
		interval:          opts.ReportInterval,
		params:            defaultTerminalParameters(opts.ReportInterval, opts.HeartbeatInterval, opts.Host, opts.Port),
		heartbeat:         true,
		point:             defaultPoint(),
	}
	if err := s.handshake(parent, opts, address, dialer); err != nil {
		if s.conn != nil {
			_ = s.conn.Close()
		}
		cancel()
		return nil, err
	}
	go s.readLoop()
	go s.heartbeatLoop(opts.HeartbeatInterval)
	return s, nil
}

func (s *Session) Done() <-chan struct{} { return s.done }

func (s *Session) Close() error {
	var err error
	s.closeOnce.Do(func() {
		s.cancel()
		err = s.conn.Close()
	})
	return err
}

func (s *Session) ReportInterval() time.Duration {
	s.stateMu.RLock()
	defer s.stateMu.RUnlock()
	return s.interval
}

func (s *Session) SetReportInterval(interval time.Duration) {
	if interval <= 0 {
		return
	}
	s.stateMu.Lock()
	s.interval = interval
	s.params["interval_seconds"] = int(interval.Seconds())
	s.stateMu.Unlock()
}

func (s *Session) TerminalParameters() map[string]any {
	return s.terminalParameters(nil)
}

func (s *Session) SetTerminalParameters(params map[string]any) {
	s.applyTerminalParameters(params)
}

func (s *Session) SetHeartbeatEnabled(enabled bool) {
	s.stateMu.Lock()
	s.heartbeat = enabled
	s.stateMu.Unlock()
}

func (s *Session) SendHeartbeat(ctx context.Context) error {
	frame, err := jtt808.EncodeHeartbeat(s.identity)
	if err != nil {
		return err
	}
	return s.sendAndWait(ctx, frame, 0x0002, "heartbeat")
}

func (s *Session) SendLocation(ctx context.Context, point simulatorconfig.Point) error {
	s.stateMu.Lock()
	s.point = point
	s.stateMu.Unlock()
	frame, err := jtt808.EncodeLocationReportWithOptions(
		s.identity, point.Latitude, point.Longitude, point.Speed, point.Heading,
		point.Altitude, pointTimestamp(point), locationOptions(point),
	)
	if err != nil {
		return err
	}
	summary := fmt.Sprintf("location lat=%.6f lng=%.6f speed=%.1f", point.Latitude, point.Longitude, point.Speed)
	if len(point.Alarms) > 0 {
		summary += " alarms=" + strings.Join(point.Alarms, ",")
	}
	return s.sendAndWait(ctx, frame, 0x0200, summary)
}

func pointTimestamp(point simulatorconfig.Point) time.Time {
	if point.Timestamp != nil {
		return point.Timestamp.UTC()
	}
	return time.Now().UTC()
}

func CredentialKey(host string, port int, identity string) string {
	return fmt.Sprintf("%s:%d|jtt808|%s", host, port, identity)
}

func (s *Session) handshake(parent context.Context, opts Options, address string, dialer net.Dialer) error {
	key := CredentialKey(opts.Host, opts.Port, opts.Identity)
	authToken := strings.TrimSpace(opts.AuthToken)
	cachedCredential := false
	if authToken == "" && opts.CredentialCache != nil {
		cached, err := opts.CredentialCache.Load(parent, key)
		switch {
		case err == nil:
			authToken = cached
			cachedCredential = true
		case errors.Is(err, credentialfile.ErrNotFound):
		case err != nil:
			return fmt.Errorf("load authentication credential: %w", err)
		}
	}
	if authToken != "" {
		err := s.authenticate(authToken)
		if err == nil || !cachedCredential || !isAuthenticationRejected(err) {
			return err
		}
		if err := opts.CredentialCache.Delete(parent, key); err != nil && !errors.Is(err, credentialfile.ErrNotFound) {
			return fmt.Errorf("clear rejected authentication credential: %w", err)
		}
		_ = s.conn.Close()
		conn, err := dialer.DialContext(parent, "tcp", address)
		if err != nil {
			return fmt.Errorf("reconnect %s after cached credential rejection: %w", address, err)
		}
		s.conn = conn
	}

	registration, err := jtt808.EncodeRegistrationWithOptions(s.identity, s.registration)
	if err != nil {
		return fmt.Errorf("encode registration: %w", err)
	}
	request, err := decodeWireFrame(registration)
	if err != nil {
		return fmt.Errorf("decode registration request: %w", err)
	}
	if err := s.writeHandshake(registration, 0x0100, "terminal registration"); err != nil {
		return err
	}
	response, err := s.readHandshakeFrame(0x8100, "registration response")
	if err != nil {
		return err
	}
	if err := validateResponseIdentity(response, s.identity); err != nil {
		return err
	}
	if len(response.Raw) < 3 || binary.BigEndian.Uint16(response.Raw[:2]) != request.SeqNum {
		return errors.New("registration response has invalid request sequence")
	}
	result := response.Raw[2]
	if result == 3 {
		if opts.CredentialCache == nil {
			return errors.New("terminal already registered and no shared credential cache is configured")
		}
		waitCtx, cancel := context.WithTimeout(parent, s.ackTimeout)
		defer cancel()
		authToken, err = waitForCredential(waitCtx, opts.CredentialCache, key)
		if err != nil {
			return fmt.Errorf("wait for concurrent registration credential: %w", err)
		}
		_ = s.conn.Close()
		s.conn, err = dialer.DialContext(parent, "tcp", address)
		if err != nil {
			return fmt.Errorf("reconnect %s after concurrent registration: %w", address, err)
		}
		return s.authenticate(authToken)
	}
	if result != 0 {
		return fmt.Errorf("registration rejected with result=%d", result)
	}
	if len(response.Raw) <= 3 {
		return errors.New("registration response has empty authentication credential")
	}
	authToken = string(response.Raw[3:])
	if opts.CredentialCache != nil {
		if err := opts.CredentialCache.Store(parent, key, authToken); err != nil {
			return fmt.Errorf("store authentication credential: %w", err)
		}
	}
	return s.authenticate(authToken)
}

func (s *Session) writeHandshake(data []byte, messageID uint16, summary string) error {
	if err := s.write(data); err != nil {
		s.emit(Event{Direction: "device_to_gateway", MessageID: formatMessageID(messageID), Summary: summary, Result: "failed", Error: err.Error()})
		return err
	}
	s.emit(Event{Direction: "device_to_gateway", MessageID: formatMessageID(messageID), Summary: summary, Result: "sent"})
	return nil
}

func (s *Session) authenticate(authToken string) error {
	auth, err := jtt808.EncodeAuth(s.identity, authToken)
	if err != nil {
		return fmt.Errorf("encode authentication: %w", err)
	}
	request, err := decodeWireFrame(auth)
	if err != nil {
		return fmt.Errorf("decode authentication request: %w", err)
	}
	if err := s.writeHandshake(auth, 0x0102, "terminal authentication"); err != nil {
		return err
	}
	response, err := s.readHandshakeFrame(0x8001, "authentication response")
	if err != nil {
		return err
	}
	if err := validateResponseIdentity(response, s.identity); err != nil {
		return err
	}
	if len(response.Raw) != 5 {
		return fmt.Errorf("authentication response body length=%d, want 5", len(response.Raw))
	}
	if binary.BigEndian.Uint16(response.Raw[:2]) != request.SeqNum || binary.BigEndian.Uint16(response.Raw[2:4]) != 0x0102 {
		return errors.New("authentication response does not reference the request")
	}
	if response.Raw[4] != 0 {
		return &authenticationRejectedError{result: response.Raw[4]}
	}
	return nil
}

func isAuthenticationRejected(err error) bool {
	var rejected *authenticationRejectedError
	return errors.As(err, &rejected)
}

func (s *Session) readHandshakeFrame(expected uint16, summary string) (*protocol.Frame, error) {
	if err := s.conn.SetReadDeadline(time.Now().Add(s.ackTimeout)); err != nil {
		return nil, err
	}
	frame, err := (&jtt808.Codec{}).Decode(s.conn)
	if err != nil {
		return nil, err
	}
	_ = s.conn.SetReadDeadline(time.Time{})
	s.emit(Event{Direction: "gateway_to_device", MessageID: formatMessageID(frame.MessageID), Summary: summary, Result: "received"})
	if frame.MessageID != expected {
		return nil, fmt.Errorf("unexpected handshake response 0x%04X, want 0x%04X", frame.MessageID, expected)
	}
	return frame, nil
}

func decodeWireFrame(data []byte) (*protocol.Frame, error) {
	return (&jtt808.Codec{}).Decode(bytes.NewReader(data))
}

func validateResponseIdentity(frame *protocol.Frame, identity string) error {
	if len(frame.DeviceID) != 12 {
		return errors.New("JT/T 808-2019/versioned handshake response is not supported")
	}
	codec := &jtt808.Codec{}
	if codec.NormalizeIdentity(frame.DeviceID) != codec.NormalizeIdentity(identity) {
		return fmt.Errorf("handshake response identity %s does not match %s", frame.DeviceID, identity)
	}
	return nil
}

func waitForCredential(ctx context.Context, cache CredentialCache, key string) (string, error) {
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		token, err := cache.Load(ctx, key)
		if err == nil {
			return token, nil
		}
		if !errors.Is(err, credentialfile.ErrNotFound) {
			return "", err
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
		}
	}
}

func (s *Session) sendAndWait(ctx context.Context, data []byte, ackMessageID uint16, summary string) error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	started := time.Now()
	if err := s.write(data); err != nil {
		s.emit(Event{Direction: "device_to_gateway", MessageID: formatMessageID(ackMessageID), Summary: summary, Result: "failed", Error: err.Error()})
		return err
	}
	s.emit(Event{Direction: "device_to_gateway", MessageID: formatMessageID(ackMessageID), Summary: summary, Result: "sent"})
	timer := time.NewTimer(s.ackTimeout)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.done:
			return io.EOF
		case <-timer.C:
			return fmt.Errorf("timeout waiting for ACK to 0x%04X", ackMessageID)
		case ack := <-s.acks:
			if ack.messageID != ackMessageID {
				continue
			}
			if !ack.success {
				return fmt.Errorf("ACK for 0x%04X failed with result=%d", ackMessageID, ack.result)
			}
			s.emit(Event{Direction: "system", MessageID: formatMessageID(ackMessageID), Summary: "gateway ACK matched", Result: "acknowledged", LatencyMS: time.Since(started).Milliseconds()})
			return nil
		}
	}
}

func (s *Session) readLoop() {
	defer close(s.done)
	defer s.cancel()
	for {
		frame, err := (&jtt808.Codec{}).Decode(s.conn)
		if err != nil {
			if s.ctx.Err() == nil && !errors.Is(err, io.EOF) && !isClosedConnection(err) {
				s.emit(Event{Direction: "system", Summary: "gateway read failed", Result: "failed", Error: err.Error()})
			}
			return
		}
		s.emit(Event{Direction: "gateway_to_device", MessageID: formatMessageID(frame.MessageID), Summary: inboundSummary(frame), Result: "received"})
		s.handleInbound(frame)
	}
}

func (s *Session) handleInbound(frame *protocol.Frame) {
	switch frame.MessageID {
	case 0x8001:
		if len(frame.Raw) < 5 {
			s.emit(Event{Direction: "system", MessageID: "0x8001", Summary: "invalid ACK", Result: "failed", Error: "ACK body is shorter than 5 bytes"})
			return
		}
		ack := acknowledgment{
			messageID: binary.BigEndian.Uint16(frame.Raw[2:4]),
			result:    uint16(frame.Raw[4]),
		}
		ack.success = ack.result == 0
		select {
		case s.acks <- ack:
		default:
			s.emit(Event{Direction: "system", MessageID: "0x8001", Summary: "ACK queue full", Result: "dropped"})
		}
	case 0x8201:
		s.respondPositionQuery()
	case 0x8103:
		s.respondSetParameters(frame)
	case 0x8104:
		s.respondQueryParameters(frame)
	case 0x8106:
		s.respondQuerySpecificParameters(frame)
	case 0x8105:
		s.respondTerminalControl(frame)
	case 0x8203:
		s.respondAlarmConfirm(frame)
	}
}

func (s *Session) respondPositionQuery() {
	s.stateMu.RLock()
	point := s.point
	s.stateMu.RUnlock()
	data, err := jtt808.EncodePositionQueryResponse(
		s.identity, point.Latitude, point.Longitude, point.Speed, point.Heading,
		point.Altitude, time.Now().UTC(), locationOptions(point),
	)
	if err == nil {
		err = s.write(data)
	}
	event := Event{Direction: "device_to_gateway", MessageID: "0x0201", Summary: "position query response", Result: "sent"}
	if err != nil {
		event.Result = "failed"
		event.Error = err.Error()
	}
	s.emit(event)
}

func (s *Session) respondSetParameters(frame *protocol.Frame) {
	updates, skipped := parseTerminalParameters(frame.Raw)
	s.applyTerminalParameters(updates)
	ack, err := jtt808.EncodeTerminalUniversalResponse(s.identity, frame.SeqNum, 0x8103, 0)
	if err == nil {
		err = s.write(ack)
	}
	event := Event{Direction: "device_to_gateway", MessageID: "0x0001", Summary: "set parameters response", Result: "sent"}
	if len(updates) > 0 {
		event.Summary = fmt.Sprintf("set parameters applied: %s", summarizeParameterUpdates(updates))
		event.TerminalParameters = copyParamMap(updates)
		if intervalSeconds, ok := intParam(updates["interval_seconds"]); ok {
			event.ReportIntervalSeconds = intervalSeconds
		}
	}
	if skipped > 0 {
		event.Summary += fmt.Sprintf(" (%d unsupported/skipped)", skipped)
	}
	if err != nil {
		event.Result = "failed"
		event.Error = err.Error()
	}
	s.emit(event)
}

func (s *Session) respondQueryParameters(frame *protocol.Frame) {
	params := s.terminalParameters(nil)
	data, err := jtt808.EncodeTerminalParameterQueryResponse(s.identity, frame.SeqNum, params)
	if err == nil {
		err = s.write(data)
	}
	event := Event{
		Direction:          "device_to_gateway",
		MessageID:          "0x0104",
		Summary:            fmt.Sprintf("parameter query response: %s", summarizeParameterUpdates(params)),
		Result:             "sent",
		TerminalParameters: params,
	}
	if err != nil {
		event.Result = "failed"
		event.Error = err.Error()
	}
	s.emit(event)
}

func (s *Session) respondQuerySpecificParameters(frame *protocol.Frame) {
	ids := parseParameterIDs(frame.Raw)
	params := s.terminalParameters(ids)
	data, err := jtt808.EncodeTerminalParameterQueryResponse(s.identity, frame.SeqNum, params)
	if err == nil {
		err = s.write(data)
	}
	event := Event{Direction: "device_to_gateway", MessageID: "0x0104", Summary: fmt.Sprintf("specific parameter query response: %s", summarizeParameterUpdates(params)), Result: "sent", TerminalParameters: params}
	if len(params) == 0 {
		event.Summary = "specific parameter query response: no supported parameters"
	}
	if err != nil {
		event.Result = "failed"
		event.Error = err.Error()
	}
	s.emit(event)
}

func (s *Session) applyTerminalParameters(updates map[string]any) {
	if len(updates) == 0 {
		return
	}
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	for key, value := range updates {
		s.params[key] = value
	}
	if intervalSeconds, ok := intParam(updates["interval_seconds"]); ok && intervalSeconds > 0 {
		s.interval = time.Duration(intervalSeconds) * time.Second
	}
}

func (s *Session) terminalParameters(ids []uint32) map[string]any {
	s.stateMu.RLock()
	defer s.stateMu.RUnlock()
	source := s.params
	if len(ids) == 0 {
		return copyParamMap(source)
	}
	result := make(map[string]any)
	for _, id := range ids {
		if name, ok := parameterNameFromID(id); ok {
			if value, exists := source[name]; exists {
				result[name] = value
			}
		}
	}
	return result
}

func (s *Session) respondTerminalControl(frame *protocol.Frame) {
	event := s.sendTerminalAck(frame, 0x8105, "terminal control acknowledged")
	if len(frame.Raw) > 0 {
		event.Summary = "terminal control acknowledged command=" + terminalControlName(frame.Raw[0])
	}
	s.emit(event)
}

func (s *Session) respondAlarmConfirm(frame *protocol.Frame) {
	s.emit(s.sendTerminalAck(frame, 0x8203, "alarm confirmation acknowledged"))
}

func (s *Session) sendTerminalAck(frame *protocol.Frame, ackMsgID uint16, summary string) Event {
	ack, err := jtt808.EncodeTerminalUniversalResponse(s.identity, frame.SeqNum, ackMsgID, 0)
	if err == nil {
		err = s.write(ack)
	}
	event := Event{Direction: "device_to_gateway", MessageID: "0x0001", Summary: summary, Result: "sent"}
	if err != nil {
		event.Result = "failed"
		event.Error = err.Error()
	}
	return event
}

func (s *Session) heartbeatLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			s.stateMu.RLock()
			enabled := s.heartbeat
			s.stateMu.RUnlock()
			if !enabled {
				continue
			}
			ctx, cancel := context.WithTimeout(s.ctx, s.ackTimeout+time.Second)
			_ = s.SendHeartbeat(ctx)
			cancel()
		}
	}
}

func (s *Session) write(data []byte) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if err := s.conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}
	defer s.conn.SetWriteDeadline(time.Time{})
	for len(data) > 0 {
		n, err := s.conn.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrUnexpectedEOF
		}
		data = data[n:]
	}
	return nil
}

func (s *Session) emit(event Event) {
	if s.onEvent == nil {
		return
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}
	if len(event.Error) > 256 {
		event.Error = event.Error[:256]
	}
	s.onEvent(event)
}

func inboundSummary(frame *protocol.Frame) string {
	switch frame.MessageID {
	case 0x8001:
		return "universal ACK"
	case 0x8103:
		return "set terminal parameters"
	case 0x8104:
		return "query terminal parameters"
	case 0x8106:
		return "query specific terminal parameters"
	case 0x8105:
		return "terminal control"
	case 0x8201:
		return "position query"
	case 0x8203:
		return "alarm confirmation"
	default:
		return "platform message"
	}
}

func terminalControlName(command byte) string {
	switch command {
	case 0x01:
		return "wireless_upgrade"
	case 0x02:
		return "connect_designated_server"
	case 0x03:
		return "shutdown"
	case 0x04:
		return "reset"
	case 0x05:
		return "factory_reset"
	case 0x06:
		return "close_data_communication"
	case 0x07:
		return "close_all_communication"
	default:
		return fmt.Sprintf("0x%02X", command)
	}
}

func defaultTerminalParameters(reportInterval, heartbeatInterval time.Duration, serverIP string, serverPort int) map[string]any {
	return map[string]any{
		"heartbeat_interval": int(heartbeatInterval.Seconds()),
		"tcp_timeout":        60,
		"server_ip":          serverIP,
		"server_port":        serverPort,
		"apn":                "openfms",
		"interval_seconds":   int(reportInterval.Seconds()),
	}
}

func parseTerminalParameters(raw []byte) (map[string]any, int) {
	updates := make(map[string]any)
	skipped := 0
	if len(raw) < 1 {
		return updates, skipped
	}
	count, offset := int(raw[0]), 1
	for i := 0; i < count && offset+5 <= len(raw); i++ {
		paramID := binary.BigEndian.Uint32(raw[offset : offset+4])
		offset += 4
		itemLen := int(raw[offset])
		offset++
		if offset+itemLen > len(raw) {
			skipped++
			break
		}
		value := raw[offset : offset+itemLen]
		offset += itemLen
		name, ok := parameterNameFromID(paramID)
		if !ok {
			skipped++
			continue
		}
		parsed, ok := parseParameterValue(name, value)
		if !ok {
			skipped++
			continue
		}
		updates[name] = parsed
	}
	return updates, skipped
}

func parseParameterIDs(raw []byte) []uint32 {
	if len(raw) < 1 {
		return nil
	}
	count, offset := int(raw[0]), 1
	ids := make([]uint32, 0, count)
	for i := 0; i < count && offset+4 <= len(raw); i++ {
		ids = append(ids, binary.BigEndian.Uint32(raw[offset:offset+4]))
		offset += 4
	}
	return ids
}

func parameterNameFromID(id uint32) (string, bool) {
	switch id {
	case 0x0001:
		return "heartbeat_interval", true
	case 0x0002:
		return "tcp_timeout", true
	case 0x0003:
		return "server_ip", true
	case 0x0004:
		return "server_port", true
	case 0x0005:
		return "apn", true
	case 0x0029:
		return "interval_seconds", true
	default:
		return "", false
	}
}

func parseParameterValue(name string, raw []byte) (any, bool) {
	switch name {
	case "server_ip", "apn":
		return string(raw), true
	default:
		value, ok := uintParamValue(raw)
		if !ok {
			return nil, false
		}
		return value, value > 0
	}
}

func uintParamValue(raw []byte) (int, bool) {
	switch len(raw) {
	case 1:
		return int(raw[0]), true
	case 2:
		return int(binary.BigEndian.Uint16(raw)), true
	case 4:
		return int(binary.BigEndian.Uint32(raw)), true
	default:
		return 0, false
	}
}

func intParam(value any) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case uint32:
		return int(v), true
	default:
		return 0, false
	}
}

func copyParamMap(source map[string]any) map[string]any {
	result := make(map[string]any, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func summarizeParameterUpdates(params map[string]any) string {
	if len(params) == 0 {
		return "none"
	}
	order := []string{"interval_seconds", "heartbeat_interval", "tcp_timeout", "server_ip", "server_port", "apn"}
	parts := make([]string, 0, len(params))
	for _, key := range order {
		if value, ok := params[key]; ok {
			parts = append(parts, fmt.Sprintf("%s=%v", key, value))
		}
	}
	return strings.Join(parts, ", ")
}

func locationOptions(point simulatorconfig.Point) jtt808.LocationOptions {
	status := uint32(0)
	if point.Ignition == nil || *point.Ignition {
		status = 0x01
	}
	return jtt808.LocationOptions{
		AlarmFlag:   alarmFlag(point.Alarms),
		Status:      status,
		Odometer:    point.Odometer,
		FuelLevel:   point.FuelLevel,
		Temperature: point.Temperature,
		Satellites:  point.Satellites,
	}
}

func alarmFlag(alarms []string) uint32 {
	var flag uint32
	for _, alarm := range alarms {
		switch alarm {
		case "sos":
			flag |= 0x01
		case "overspeed":
			flag |= 0x02
		case "fatigue_driving":
			flag |= 0x04
		case "positioning_fault":
			flag |= 0x08
		case "vibration":
			flag |= 0x20000000
		case "power_off":
			flag |= 0x40000000
		}
	}
	return flag
}

func defaultPoint() simulatorconfig.Point {
	return simulatorconfig.Point{Latitude: 31.230416, Longitude: 121.473701}
}

func formatMessageID(messageID uint16) string { return fmt.Sprintf("0x%04X", messageID) }

func isClosedConnection(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "closed network connection") || strings.Contains(text, "connection reset")
}

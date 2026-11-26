package server

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/core/ingestiondiag"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/session"
	"github.com/openfms-hub/open-fms/internal/infra/redis"
)

type Server struct {
	Codec            protocol.Codec
	Manager          *session.Manager
	Redis            *redis.Client
	Diagnostics      diagnosticPublisher
	TenantID         string
	Port             int
	HandshakeTimeout time.Duration
	OnEvent          func(deviceID string, evt any)

	listener net.Listener
	done     chan struct{}
	stopOnce sync.Once
}

type diagnosticPublisher interface {
	PublishIngestionDiagnostic(context.Context, ingestiondiag.Event) error
}

func (s *Server) Listen() error {
	if s.Codec == nil {
		return fmt.Errorf("gateway server codec is required")
	}
	if s.Manager == nil {
		return fmt.Errorf("gateway server manager is required")
	}
	if s.TenantID == "" {
		s.TenantID = "default"
	}
	s.done = make(chan struct{})

	port := s.listenPort()
	if port <= 0 || port > 65535 {
		return fmt.Errorf("invalid %s gateway port: %d", s.Codec.Name(), port)
	}

	addr := fmt.Sprintf(":%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", s.Codec.Name(), err)
	}
	s.listener = ln
	slog.Info("gateway listening", "event", "gateway_listening", "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "port", port)

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-s.done:
				return nil
			default:
				return fmt.Errorf("accept %s: %w", s.Codec.Name(), err)
			}
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) listenPort() int {
	if s.Port != 0 {
		return s.Port
	}
	return s.Codec.Port()
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	connectionID := uuid.NewString()
	remoteAddr := conn.RemoteAddr().String()
	deviceID := ""
	slog.Debug("gateway connection accepted",
		"event", "connection_accepted",
		"connection_id", connectionID,
		"protocol", s.Codec.Name(),
		"remote_addr", remoteAddr)
	defer func() {
		args := []any{"event", "connection_ended", "connection_id", connectionID, "protocol_device_id", deviceID, "protocol", s.Codec.Name(), "remote_addr", remoteAddr}
		if deviceID == "" {
			slog.Debug("gateway connection ended before identity", args...)
		} else {
			slog.Info("gateway connection ended", args...)
		}
	}()

	timeout := s.HandshakeTimeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	deadline := time.Now().Add(timeout)
	if err := conn.SetDeadline(deadline); err != nil {
		return
	}
	handshakeCtx, cancelHandshake := context.WithDeadline(context.Background(), deadline)
	defer cancelHandshake()
	var sess *protocol.DeviceSession
	var err error
	if contextual, ok := s.Codec.(interface {
		HandshakeContext(context.Context, net.Conn) (*protocol.DeviceSession, error)
	}); ok {
		sess, err = contextual.HandshakeContext(handshakeCtx, conn)
	} else {
		sess, err = s.Codec.Handshake(conn)
	}
	if err != nil {
		if errors.Is(err, io.EOF) {
			slog.Debug("handshake closed before data", "event", "handshake_closed", "connection_id", connectionID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr)
		} else {
			slog.Warn("handshake failed", "event", "handshake_failed", "connection_id", connectionID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr, "err", err)
		}
		return
	}
	if err := conn.SetDeadline(time.Time{}); err != nil {
		return
	}
	deviceID = sess.DeviceID
	if err := s.Manager.Register(sess); err != nil {
		slog.Error("register session failed", "event", "session_register_failed", "connection_id", connectionID, "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr, "err", err)
		s.publishDiagnosticError(connectionID, remoteAddr, sess.DeviceID, "session_register", "", err)
		return
	}
	defer func() {
		if s.Manager.UnregisterSession(sess) {
			s.publishDiagnostic(ingestiondiag.Event{
				Event:            ingestiondiag.EventDisconnected,
				ConnectionID:     connectionID,
				Protocol:         s.Codec.Name(),
				RemoteAddr:       remoteAddr,
				ProtocolDeviceID: sess.DeviceID,
			})
		}
	}()

	heartbeat := s.Codec.HeartbeatInterval()
	readTimeout := heartbeat * 2

	slog.Info("device connected", "event", "device_connected", "connection_id", connectionID, "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr, "heartbeat", heartbeat)
	s.publishDiagnostic(ingestiondiag.Event{
		Event:            ingestiondiag.EventConnected,
		ConnectionID:     connectionID,
		Protocol:         s.Codec.Name(),
		RemoteAddr:       remoteAddr,
		ProtocolDeviceID: sess.DeviceID,
	})

	reader := bufio.NewReader(conn)
	for {
		if err := conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			slog.Error("set read deadline failed", "event", "read_deadline_failed", "connection_id", connectionID, "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr, "err", err)
			s.publishDiagnosticError(connectionID, remoteAddr, sess.DeviceID, "read_deadline", "", err)
			return
		}

		frame, err := s.Codec.Decode(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				slog.Info("device disconnected", "event", "device_disconnected", "connection_id", connectionID, "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr)
			} else if ne, ok := err.(net.Error); ok && ne.Timeout() {
				slog.Warn("heartbeat timeout, closing connection",
					"event", "heartbeat_timeout",
					"connection_id", connectionID, "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr,
					"timeout", readTimeout)
				s.publishDiagnosticError(connectionID, remoteAddr, sess.DeviceID, "heartbeat_timeout", "", err)
			} else if isConnectionClosed(err) {
				slog.Info("device connection closed", "event", "device_connection_closed", "connection_id", connectionID, "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr, "err", err)
			} else {
				slog.Error("decode error", "event", "frame_decode_failed", "connection_id", connectionID, "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr, "err", err)
				s.publishDiagnosticError(connectionID, remoteAddr, sess.DeviceID, "frame_decode", "", err)
			}
			return
		}
		if frame.DeviceID == "" {
			frame.DeviceID = sess.DeviceID
		} else {
			observed := frame.DeviceID
			if normalizer, ok := s.Codec.(interface{ NormalizeIdentity(string) string }); ok {
				observed = normalizer.NormalizeIdentity(observed)
			}
			if observed != sess.DeviceID {
				slog.Warn("session identity mismatch", "event", "session_identity_mismatch", "connection_id", connectionID, "protocol_device_id", sess.DeviceID, "observed_device_id", observed, "protocol", s.Codec.Name())
				return
			}
		}
		observedAt := frame.ReceivedAt
		if observedAt.IsZero() {
			observedAt = time.Now().UTC()
		}
		s.Manager.Touch(sess, observedAt)
		messageID := fmt.Sprintf("0x%04x", frame.MessageID)
		slog.Debug("protocol frame decoded", "event", "frame_decoded", "connection_id", connectionID, "protocol_device_id", sess.DeviceID, "protocol", s.Codec.Name(), "remote_addr", remoteAddr, "message_id", messageID)

		if ack, _ := s.Codec.EncodeAck(frame); ack != nil {
			sess.WriteMu.Lock()
			if _, err := conn.Write(ack); err != nil {
				sess.WriteMu.Unlock()
				slog.Error("write ack failed", "event", "ack_write_failed", "connection_id", connectionID, "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr,
					"msg_id", fmt.Sprintf("0x%04x", frame.MessageID), "err", err)
				s.publishDiagnosticError(connectionID, remoteAddr, sess.DeviceID, "ack_write", messageID, err)
				return
			}
			sess.WriteMu.Unlock()
		}
		s.publishDiagnostic(ingestiondiag.Event{Event: ingestiondiag.EventProtocolMessage, ConnectionID: connectionID, Protocol: s.Codec.Name(), RemoteAddr: remoteAddr, ProtocolDeviceID: sess.DeviceID, MessageID: messageID, OccurredAt: observedAt})

		normalized, err := s.Codec.Normalize(frame)
		if err != nil {
			slog.Error("normalize error", "event", "frame_normalize_failed", "connection_id", connectionID, "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr,
				"msg_id", fmt.Sprintf("0x%04x", frame.MessageID), "err", err)
			s.publishDiagnosticError(connectionID, remoteAddr, sess.DeviceID, "frame_normalize", messageID, err)
			continue
		}

		if normalized == nil {
			continue
		}

		if media, ok := normalized.(*protocol.NormalizedMediaPacket); ok {
			slog.Info("media packet observed",
				"event", "media_packet_observed",
				"protocol_device_id", sess.DeviceID,
				"device", sess.DeviceID,
				"protocol", s.Codec.Name(),
				"codec", s.Codec.Name(),
				"channel_id", media.ChannelID,
				"seq", media.Sequence,
				"payload_bytes", media.PayloadBytes,
				"boundary", media.Boundary)
		}

		publishedTelemetry, subscribers, err := s.publish(sess.DeviceID, normalized)
		if err != nil {
			s.publishDiagnosticError(connectionID, remoteAddr, sess.DeviceID, "gateway_publish", messageID, err)
		} else if publishedTelemetry {
			slog.Info("gateway telemetry published", "event", "gateway_publish_succeeded", "connection_id", connectionID, "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote_addr", remoteAddr, "message_id", messageID, "redis_subscribers", subscribers)
			s.publishDiagnostic(ingestiondiag.Event{Event: ingestiondiag.EventGatewayPublished, ConnectionID: connectionID, Protocol: s.Codec.Name(), RemoteAddr: remoteAddr, ProtocolDeviceID: sess.DeviceID, MessageID: messageID})
		}

		if s.OnEvent != nil {
			s.OnEvent(sess.DeviceID, normalized)
		}
	}
}

func (s *Server) publish(deviceID string, evt any) (bool, int, error) {
	if s.Redis == nil {
		return false, 0, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	switch e := evt.(type) {
	case *protocol.NormalizedTelemetry:
		subscribers, err := s.publishSingleTelemetry(ctx, deviceID, e)
		return true, subscribers, err
	case []protocol.NormalizedTelemetry:
		subscribers := 0
		for i := range e {
			count, err := s.publishSingleTelemetry(ctx, deviceID, &e[i])
			subscribers += count
			if err != nil {
				return false, subscribers, err
			}
		}
		return len(e) > 0, subscribers, nil
	case []protocol.AlarmEvent:
		for i := range e {
			if err := s.Redis.PublishAlarm(ctx, s.TenantID, &e[i]); err != nil {
				slog.Error("publish alarm failed", "device", deviceID, "err", err)
			}
		}
	case *protocol.AlarmEvent:
		if err := s.Redis.PublishAlarm(ctx, s.TenantID, e); err != nil {
			slog.Error("publish alarm failed", "device", deviceID, "err", err)
		}
	}
	return false, 0, nil
}

func (s *Server) publishSingleTelemetry(ctx context.Context, deviceID string, e *protocol.NormalizedTelemetry) (int, error) {
	slog.Info("publishing gateway telemetry", "event", "gateway_publish_attempt", "protocol_device_id", deviceID, "device", deviceID, "protocol", e.Protocol)
	subscribers, err := s.Redis.PublishTelemetryWithSubscribers(ctx, deviceID, e)
	if err != nil {
		slog.Error("publish telemetry failed", "event", "gateway_publish_failed", "protocol_device_id", deviceID, "device", deviceID, "protocol", e.Protocol, "err", err)
		return 0, err
	}
	for i := range e.Alarms {
		if err := s.Redis.PublishAlarm(ctx, s.TenantID, &e.Alarms[i]); err != nil {
			slog.Error("publish alarm failed", "device", deviceID, "err", err)
		}
	}
	return subscribers, nil
}

func (s *Server) publishDiagnostic(event ingestiondiag.Event) {
	if s.Diagnostics == nil {
		return
	}
	event.TenantHint = s.TenantID
	event.Protocol = strings.ReplaceAll(event.Protocol, "-", "_")
	event.ApplyDefaults()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := s.Diagnostics.PublishIngestionDiagnostic(ctx, event); err != nil {
		slog.Warn("publish ingestion diagnostic failed", "event", event.Event, "connection_id", event.ConnectionID, "protocol", event.Protocol, "err", err)
	}
}

func (s *Server) publishDiagnosticError(connectionID, remoteAddr, deviceID, stage, messageID string, err error) {
	if err == nil {
		return
	}
	s.publishDiagnostic(ingestiondiag.Event{
		Event:            ingestiondiag.EventError,
		ConnectionID:     connectionID,
		Protocol:         s.Codec.Name(),
		RemoteAddr:       remoteAddr,
		ProtocolDeviceID: deviceID,
		MessageID:        messageID,
		ErrorStage:       stage,
		ErrorSummary:     err.Error(),
	})
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.stopOnce.Do(func() {
		if s.done != nil {
			close(s.done)
		}
		if s.listener != nil {
			if err := s.listener.Close(); err != nil {
				slog.Warn("listener close error", "codec", s.Codec.Name(), "err", err)
			}
		}
	})
	slog.Info("gateway server stopped", "codec", s.Codec.Name())
	return nil
}

func (s *Server) SendCommand(cmd protocol.Command) error {
	sess, ok := s.Manager.Get(s.Codec.Name(), cmd.DeviceID)
	if !ok {
		return fmt.Errorf("device not connected: %s", cmd.DeviceID)
	}
	data, err := s.Codec.Encode(cmd)
	if err != nil {
		return fmt.Errorf("encode command: %w", err)
	}
	sess.WriteMu.Lock()
	defer sess.WriteMu.Unlock()
	_ = connSetWriteTimeout(sess.Conn, 5*time.Second)
	defer sess.Conn.SetWriteDeadline(time.Time{})
	_, err = sess.Conn.Write(data)
	return err
}

func connSetWriteTimeout(conn net.Conn, d time.Duration) error {
	return conn.SetWriteDeadline(time.Now().Add(d))
}

func isConnectionClosed(err error) bool {
	if err == nil {
		return false
	}
	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		return false
	}
	if opErr.Op != "read" {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "connection reset by peer") ||
		strings.Contains(msg, "use of closed network connection")
}

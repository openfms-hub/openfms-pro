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

	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/session"
	"github.com/openfms-hub/open-fms/internal/infra/redis"
)

type Server struct {
	Codec    protocol.Codec
	Manager  *session.Manager
	Redis    *redis.Client
	TenantID string
	Port     int
	OnEvent  func(deviceID string, evt any)

	listener net.Listener
	done     chan struct{}
	stopOnce sync.Once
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

	sess, err := s.Codec.Handshake(conn)
	if err != nil {
		if errors.Is(err, io.EOF) {
			slog.Debug("handshake closed before data", "event", "handshake_closed", "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote", conn.RemoteAddr())
		} else {
			slog.Warn("handshake failed", "event", "handshake_failed", "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "remote", conn.RemoteAddr(), "err", err)
		}
		return
	}
	if err := s.Manager.Register(sess); err != nil {
		slog.Error("register session failed", "event", "session_register_failed", "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "err", err)
		return
	}
	defer s.Manager.UnregisterSession(sess)

	heartbeat := s.Codec.HeartbeatInterval()
	readTimeout := heartbeat * 2

	slog.Info("device connected", "event", "device_connected", "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "heartbeat", heartbeat)

	reader := bufio.NewReader(conn)
	for {
		if err := conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			slog.Error("set read deadline failed", "event", "read_deadline_failed", "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "err", err)
			return
		}

		frame, err := s.Codec.Decode(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				slog.Info("device disconnected", "event", "device_disconnected", "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name())
			} else if ne, ok := err.(net.Error); ok && ne.Timeout() {
				slog.Warn("heartbeat timeout, closing connection",
					"event", "heartbeat_timeout",
					"protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(),
					"timeout", readTimeout)
			} else if isConnectionClosed(err) {
				slog.Info("device connection closed", "event", "device_connection_closed", "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "err", err)
			} else {
				slog.Error("decode error", "event", "frame_decode_failed", "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(), "err", err)
			}
			return
		}
		if frame.DeviceID == "" {
			frame.DeviceID = sess.DeviceID
		}

		if ack, _ := s.Codec.EncodeAck(frame); ack != nil {
			sess.WriteMu.Lock()
			if _, err := conn.Write(ack); err != nil {
				sess.WriteMu.Unlock()
				slog.Error("write ack failed", "event", "ack_write_failed", "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(),
					"msg_id", fmt.Sprintf("0x%04x", frame.MessageID), "err", err)
				return
			}
			sess.WriteMu.Unlock()
		}

		normalized, err := s.Codec.Normalize(frame)
		if err != nil {
			slog.Error("normalize error", "event", "frame_normalize_failed", "protocol_device_id", sess.DeviceID, "device", sess.DeviceID, "protocol", s.Codec.Name(), "codec", s.Codec.Name(),
				"msg_id", fmt.Sprintf("0x%04x", frame.MessageID), "err", err)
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

		s.publish(sess.DeviceID, normalized)

		if s.OnEvent != nil {
			s.OnEvent(sess.DeviceID, normalized)
		}
	}
}

func (s *Server) publish(deviceID string, evt any) {
	if s.Redis == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	switch e := evt.(type) {
	case *protocol.NormalizedTelemetry:
		s.publishSingleTelemetry(ctx, deviceID, e)
	case []protocol.NormalizedTelemetry:
		for i := range e {
			s.publishSingleTelemetry(ctx, deviceID, &e[i])
		}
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
}

func (s *Server) publishSingleTelemetry(ctx context.Context, deviceID string, e *protocol.NormalizedTelemetry) {
	if err := s.Redis.PublishTelemetry(ctx, deviceID, e); err != nil {
		slog.Error("publish telemetry failed", "device", deviceID, "err", err)
	}
	for i := range e.Alarms {
		if err := s.Redis.PublishAlarm(ctx, s.TenantID, &e.Alarms[i]); err != nil {
			slog.Error("publish alarm failed", "device", deviceID, "err", err)
		}
	}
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
	sess, ok := s.Manager.Get(cmd.DeviceID)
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

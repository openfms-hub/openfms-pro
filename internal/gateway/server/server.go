package server

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/session"
	"github.com/openfms-hub/open-fms/internal/infra/redis"
)

type Server struct {
	Codec     protocol.Codec
	Manager   *session.Manager
	Redis     *redis.Client
	TenantID  string
	OnEvent   func(deviceID string, evt any)

	listener net.Listener
	done     chan struct{}
}

func (s *Server) Listen() error {
	if s.TenantID == "" {
		s.TenantID = "default"
	}
	s.done = make(chan struct{})

	addr := fmt.Sprintf(":%d", s.Codec.Port())
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", s.Codec.Name(), err)
	}
	s.listener = ln
	slog.Info("gateway listening", "codec", s.Codec.Name(), "port", s.Codec.Port())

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

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	sess, err := s.Codec.Handshake(conn)
	if err != nil {
		slog.Warn("handshake failed", "codec", s.Codec.Name(), "remote", conn.RemoteAddr(), "err", err)
		return
	}
	s.Manager.Register(sess)
	defer s.Manager.Unregister(sess.DeviceID)

	heartbeat := s.Codec.HeartbeatInterval()
	readTimeout := heartbeat * 2

	slog.Info("device connected", "device", sess.DeviceID, "codec", s.Codec.Name(), "heartbeat", heartbeat)

	reader := bufio.NewReader(conn)
	for {
		if err := conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			slog.Error("set read deadline failed", "device", sess.DeviceID, "codec", s.Codec.Name(), "err", err)
			return
		}

		frame, err := s.Codec.Decode(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				slog.Info("device disconnected", "device", sess.DeviceID, "codec", s.Codec.Name())
			} else if ne, ok := err.(net.Error); ok && ne.Timeout() {
				slog.Warn("heartbeat timeout, closing connection",
					"device", sess.DeviceID, "codec", s.Codec.Name(),
					"timeout", readTimeout)
			} else {
				slog.Error("decode error", "device", sess.DeviceID, "codec", s.Codec.Name(), "err", err)
			}
			return
		}
		if frame.DeviceID == "" {
			frame.DeviceID = sess.DeviceID
		}

		if ack, _ := s.Codec.EncodeAck(frame); ack != nil {
			if _, err := conn.Write(ack); err != nil {
				slog.Error("write ack failed", "device", sess.DeviceID, "codec", s.Codec.Name(),
					"msg_id", fmt.Sprintf("0x%04x", frame.MessageID), "err", err)
				return
			}
		}

		normalized, err := s.Codec.Normalize(frame)
		if err != nil {
			slog.Error("normalize error", "device", sess.DeviceID, "codec", s.Codec.Name(),
				"msg_id", fmt.Sprintf("0x%04x", frame.MessageID), "err", err)
			continue
		}

		if normalized == nil {
			continue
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
	close(s.done)
	if s.listener != nil {
		if err := s.listener.Close(); err != nil {
			slog.Warn("listener close error", "codec", s.Codec.Name(), "err", err)
		}
	}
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
	_ = connSetWriteTimeout(sess.Conn, 5*time.Second)
	_, err = sess.Conn.Write(data)
	return err
}

func connSetWriteTimeout(conn net.Conn, d time.Duration) error {
	return conn.SetWriteDeadline(time.Now().Add(d))
}

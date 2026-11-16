package main

import (
	"context"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt1078"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt808"
	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
	"github.com/openfms-hub/open-fms/internal/simulator/credentialfile"
	"github.com/openfms-hub/open-fms/internal/simulator/engine"
	"github.com/openfms-hub/open-fms/internal/simulator/jtt808client"
)

func main() {
	configPath := flag.String("config", "deploy/simulator/openfms-demo.yaml", "path to simulator YAML config")
	mode := flag.String("mode", "", "runtime mode override: ci-once or demo-loop")
	host := flag.String("host", "", "gateway host override")
	validateConfig := flag.Bool("validate-config", false, "validate configuration and exit without connecting")
	credentialDir := flag.String("credential-dir", envOrDefault("SIMULATOR_CREDENTIAL_DIR", "/var/lib/openfms-simulator/credentials"), "directory for persisted JT/T 808 credentials")
	flag.Parse()

	cfg, err := simulatorconfig.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if *mode != "" {
		cfg.Runtime.Mode = *mode
	}
	if *host != "" {
		cfg.Gateway.Host = *host
	}
	if err := cfg.Validate(); err != nil {
		log.Fatalf("validate config overrides: %v", err)
	}
	if *validateConfig {
		log.Printf("event=simulator_config_valid mode=%s scenarios=%d", cfg.Runtime.Mode, len(cfg.Scenarios))
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("event=simulator_starting mode=%s scenarios=%d gateway=%s", cfg.Runtime.Mode, len(cfg.Scenarios), cfg.Gateway.Host)
	credentialStore, err := credentialfile.New(*credentialDir)
	if err != nil {
		log.Fatalf("initialize simulator credentials: %v", err)
	}
	runner := &deviceExecutor{timeScale: cfg.Runtime.TimeScale, credentialCache: credentialStore}
	err = engine.New(cfg, runner).Run(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Printf("event=simulator_failed error=%v", err)
		os.Exit(1)
	}
	log.Println("event=simulator_stopped")
}

type deviceExecutor struct {
	timeScale         float64
	credentialCache   jtt808client.CredentialCache
	dialJTT808        func(context.Context, jtt808client.Options) (cliJTT808Session, error)
	reconnectBackoffs []time.Duration
}

type cliJTT808Session interface {
	Close() error
	ReportInterval() time.Duration
	SetReportInterval(time.Duration)
	SendHeartbeat(context.Context) error
	SendLocation(context.Context, simulatorconfig.Point) error
}

func (e *deviceExecutor) Execute(ctx context.Context, gateway simulatorconfig.Gateway, scenario simulatorconfig.Scenario, device simulatorconfig.Device, cycle int) (err error) {
	identity := device.Identity.TerminalID
	if device.Protocol == "teltonika_fmb" {
		identity = device.Identity.IMEI
	}
	port := gateway.Ports[device.Protocol]
	target := net.JoinHostPort(gateway.Host, fmt.Sprintf("%d", port))
	log.Printf("event=device_starting scenario=%s device=%s protocol=%s protocol_device_id=%s target=%s report_interval=%s cycle=%d", scenario.Name, device.Name, device.Protocol, identity, target, device.Interval.Duration, cycle)
	defer func() {
		if err != nil {
			log.Printf("event=device_failed scenario=%s device=%s protocol=%s protocol_device_id=%s target=%s cycle=%d error=%v", scenario.Name, device.Name, device.Protocol, identity, target, cycle, err)
			return
		}
		log.Printf("event=device_completed scenario=%s device=%s protocol=%s protocol_device_id=%s target=%s cycle=%d", scenario.Name, device.Name, device.Protocol, identity, target, cycle)
	}()

	if device.Protocol == "jtt808" {
		return e.executeJTT808(ctx, gateway, scenario, device, cycle)
	}
	if device.Protocol == "jtt1078" {
		return e.executeJTT1078(ctx, gateway, scenario, device, cycle)
	}

	address := target
	dialer := net.Dialer{Timeout: gateway.ConnectTimeout.Duration}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("connect %s: %w", address, err)
	}
	defer conn.Close()

	switch device.Protocol {
	case "teltonika_fmb":
		if err := teltonikaHandshake(conn, identity, gateway.AckTimeout.Duration); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported protocol %q", device.Protocol)
	}

	log.Printf("event=device_connected scenario=%s device=%s protocol=%s protocol_device_id=%s target=%s report_interval=%s cycle=%d", scenario.Name, device.Name, device.Protocol, identity, target, device.Interval.Duration, cycle)
	for index, point := range device.Route {
		if index > 0 {
			if err := wait(ctx, scaled(device.Interval.Duration, e.timeScale)); err != nil {
				return err
			}
		}
		switch device.Protocol {
		case "jtt808":
			if err := sendJTT808Location(conn, identity, point, gateway.AckTimeout.Duration, nil); err != nil {
				return fmt.Errorf("route point %d: %w", index, err)
			}
		case "teltonika_fmb":
			if err := sendTeltonikaAVL(conn, point, gateway.AckTimeout.Duration); err != nil {
				return fmt.Errorf("route point %d: %w", index, err)
			}
		}
		log.Printf("event=telemetry_sent scenario=%s device=%s protocol=%s protocol_device_id=%s message_type=avl_data codec_id=8 cycle=%d point=%d lat=%.6f lng=%.6f speed=%.1f", scenario.Name, device.Name, device.Protocol, identity, cycle, index+1, point.Latitude, point.Longitude, point.Speed)
	}
	return nil
}

func (e *deviceExecutor) executeJTT1078(ctx context.Context, gateway simulatorconfig.Gateway, scenario simulatorconfig.Scenario, device simulatorconfig.Device, cycle int) error {
	identity := device.Identity.TerminalID
	port := gateway.Ports["jtt1078"]
	address := net.JoinHostPort(gateway.Host, fmt.Sprintf("%d", port))
	dialer := net.Dialer{Timeout: gateway.ConnectTimeout.Duration}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("connect %s: %w", address, err)
	}
	defer conn.Close()

	if len(device.MediaSessions) == 0 {
		return errors.New("jtt1078 requires at least one media_session")
	}
	if err := sendJTT1078Hello(conn, identity); err != nil {
		return fmt.Errorf("send hello: %w", err)
	}
	log.Printf("event=device_connected scenario=%s device=%s protocol=%s protocol_device_id=%s target=%s report_interval=%s cycle=%d media_sessions=%d", scenario.Name, device.Name, device.Protocol, identity, address, device.Interval.Duration, cycle, len(device.MediaSessions))

	for index, session := range device.MediaSessions {
		if index > 0 {
			if err := wait(ctx, scaled(device.Interval.Duration, e.timeScale)); err != nil {
				return err
			}
		}
		if err := sendJTT1078RealtimeResponse(conn, identity, session, gateway.AckTimeout.Duration); err != nil {
			return fmt.Errorf("media session %q realtime response: %w", session.Name, err)
		}
		if err := sendJTT1078ControlResponse(conn, identity, session, gateway.AckTimeout.Duration); err != nil {
			return fmt.Errorf("media session %q control response: %w", session.Name, err)
		}
		rtpPackets := 0
		if session.RTP.Enabled {
			sent, err := sendJTT1078RTP(ctx, conn, identity, session, e.timeScale)
			if err != nil {
				return fmt.Errorf("media session %q rtp upload: %w", session.Name, err)
			}
			rtpPackets = sent
		}
		boundary := "no_rtp_no_media_object"
		if rtpPackets > 0 {
			boundary = "rtp_transport_only_no_media_object"
		}
		log.Printf("event=media_session_sent scenario=%s device=%s protocol=%s protocol_device_id=%s message_type=media_session_response message_ids=0x9102,0x9202 cycle=%d media_session=%s channel=%s request_status=%s control_status=%s placeholder_status=%s rtp_packets=%d boundary=%s", scenario.Name, device.Name, device.Protocol, identity, cycle, session.Name, session.ChannelNo, mediaStatus(session.RequestStatus), mediaStatus(session.ControlStatus), mediaStatus(session.PlaceholderStatus), rtpPackets, boundary)
	}
	if device.KeepaliveDuration.Duration > 0 {
		log.Printf("event=keepalive_started scenario=%s device=%s protocol=%s cycle=%d keepalive=%s", scenario.Name, device.Name, device.Protocol, cycle, scaled(device.KeepaliveDuration.Duration, e.timeScale))
		if err := keepaliveJTT1078(ctx, conn, identity, scaled(device.KeepaliveDuration.Duration, e.timeScale), scaled(device.HeartbeatInterval.Duration/2, e.timeScale)); err != nil {
			return err
		}
	}
	return nil
}

func keepaliveJTT1078(ctx context.Context, conn net.Conn, identity string, duration time.Duration, interval time.Duration) error {
	if duration <= 0 {
		return nil
	}
	if interval <= 0 {
		interval = 15 * time.Second
	}
	deadline := time.NewTimer(duration)
	defer deadline.Stop()
	keepalive := time.NewTicker(interval)
	defer keepalive.Stop()
	poll := time.NewTicker(500 * time.Millisecond)
	defer poll.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return nil
		case <-keepalive.C:
			if err := sendJTT1078Hello(conn, identity); err != nil {
				return fmt.Errorf("send keepalive: %w", err)
			}
		case <-poll.C:
			if err := readJTT1078DownlinkIfAvailable(conn, identity); err != nil {
				return err
			}
		}
	}
}

func readJTT1078DownlinkIfAvailable(conn net.Conn, identity string) error {
	if err := conn.SetReadDeadline(time.Now().Add(150 * time.Millisecond)); err != nil {
		return err
	}
	frame, err := (&jtt1078.Codec{}).Decode(conn)
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return nil
		}
		if errors.Is(err, io.EOF) {
			return err
		}
		return fmt.Errorf("read jtt1078 downlink: %w", err)
	}
	if frame.MessageID == 0x8001 {
		return nil
	}
	if frame.MessageID != 0x9201 {
		log.Printf("event=downlink_ignored protocol=jtt1078 protocol_device_id=%s message_id=0x%04X", maskIdentity(identity), frame.MessageID)
		return nil
	}
	channelID := 0
	controlType := 0
	streamType := 0
	if len(frame.Raw) >= 3 {
		channelID = int(frame.Raw[0])
		controlType = int(frame.Raw[1])
		streamType = int(frame.Raw[2])
	}
	log.Printf("event=command_received protocol=jtt1078 command=stop_live_video protocol_device_id=%s channel_id=%d control_type=%d stream_type=%d", maskIdentity(identity), channelID, controlType, streamType)
	if err := sendJTT1078ControlResponse(conn, identity, simulatorconfig.MediaSession{ControlResult: 0}, 3*time.Second); err != nil {
		return fmt.Errorf("send jtt1078 stop response: %w", err)
	}
	return nil
}

func sendJTT1078Hello(conn net.Conn, phone string) error {
	frame, err := jtt1078.EncodeRealtimeAVResponse(phone, 1, 0, 0, 0, "")
	if err != nil {
		return err
	}
	return writeAll(conn, frame)
}

func sendJTT1078RealtimeResponse(conn net.Conn, phone string, session simulatorconfig.MediaSession, ackTimeout time.Duration) error {
	frame, err := jtt1078.EncodeRealtimeAVResponse(phone, byte(session.Result), byte(session.ChannelID), byte(session.AVType), byte(session.StreamType), session.StreamAddr)
	if err != nil {
		return err
	}
	if err := writeAll(conn, frame); err != nil {
		return err
	}
	return readJTT1078Ack(conn, ackTimeout, 0x9102)
}

func sendJTT1078ControlResponse(conn net.Conn, phone string, session simulatorconfig.MediaSession, ackTimeout time.Duration) error {
	frame, err := jtt1078.EncodeRealtimeAVControlResponse(phone, byte(session.ControlResult))
	if err != nil {
		return err
	}
	if err := writeAll(conn, frame); err != nil {
		return err
	}
	return readJTT1078Ack(conn, ackTimeout, 0x9202)
}

func sendJTT1078RTP(ctx context.Context, conn net.Conn, phone string, session simulatorconfig.MediaSession, timeScale float64) (int, error) {
	for i := 0; i < session.RTP.Packets; i++ {
		if i > 0 {
			if err := wait(ctx, scaled(session.RTP.Interval.Duration, timeScale)); err != nil {
				return i, err
			}
		}
		payload := deterministicRTPPayload(session, i)
		frame, err := jtt1078.EncodeRTPPacket(
			phone,
			byte(session.ChannelID),
			uint16(i+1),
			uint64(time.Now().UnixMilli()),
			byte(session.RTP.DataType),
			byte(session.RTP.Subpackage),
			payload,
		)
		if err != nil {
			return i, err
		}
		if err := writeAll(conn, frame); err != nil {
			return i, err
		}
	}
	return session.RTP.Packets, nil
}

func deterministicRTPPayload(session simulatorconfig.MediaSession, packetIndex int) []byte {
	payload := make([]byte, session.RTP.PayloadBytes)
	seed := byte(session.ChannelID + packetIndex)
	for i := range payload {
		payload[i] = seed ^ byte(i%251)
	}
	return payload
}

func readJTT1078Ack(conn net.Conn, timeout time.Duration, ackMsgID uint16) error {
	if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}
	frame, err := (&jtt1078.Codec{}).Decode(conn)
	if err != nil {
		return err
	}
	if frame.MessageID != 0x8001 {
		return fmt.Errorf("unexpected ack message 0x%04X", frame.MessageID)
	}
	if len(frame.Raw) < 6 {
		return fmt.Errorf("ack body too short: %d", len(frame.Raw))
	}
	gotAckMsgID := binary.BigEndian.Uint16(frame.Raw[0:2])
	result := binary.BigEndian.Uint16(frame.Raw[4:6])
	if gotAckMsgID != ackMsgID {
		return fmt.Errorf("ack referenced 0x%04X, want 0x%04X", gotAckMsgID, ackMsgID)
	}
	if result != 0 {
		return fmt.Errorf("ack for 0x%04X failed with result=%d", ackMsgID, result)
	}
	return nil
}

func mediaStatus(status string) string {
	if status == "" {
		return "pending"
	}
	return status
}

func (e *deviceExecutor) executeJTT808(ctx context.Context, gateway simulatorconfig.Gateway, scenario simulatorconfig.Scenario, device simulatorconfig.Device, cycle int) error {
	identity := device.Identity.TerminalID
	session, err := e.connectJTT808(ctx, gateway, identity, device)
	if err != nil {
		return err
	}
	defer func() {
		if session != nil {
			_ = session.Close()
		}
	}()

	reportInterval := device.Interval.Duration
	if err := session.SendHeartbeat(ctx); err != nil {
		return fmt.Errorf("initial heartbeat: %w", err)
	}
	address := net.JoinHostPort(gateway.Host, fmt.Sprintf("%d", gateway.Ports["jtt808"]))
	log.Printf("event=device_connected scenario=%s device=%s protocol=%s protocol_device_id=%s target=%s report_interval=%s cycle=%d", scenario.Name, device.Name, device.Protocol, identity, address, reportInterval, cycle)

	reconnectAfter := make(map[int]struct{}, len(device.ReconnectAfter))
	for _, point := range device.ReconnectAfter {
		reconnectAfter[point] = struct{}{}
	}

	for index, point := range device.Route {
		if index > 0 {
			reportInterval = currentReportInterval(session, reportInterval)
			if err := wait(ctx, scaled(reportInterval, e.timeScale)); err != nil {
				return err
			}
		}
		if err := session.SendLocation(ctx, point); err != nil {
			reportInterval = currentReportInterval(session, reportInterval)
			_ = session.Close()
			session, err = e.reconnectAndSendJTT808(ctx, gateway, identity, device, reportInterval, point)
			if err != nil {
				return fmt.Errorf("route point %d: %w", index, err)
			}
		}
		log.Printf("event=telemetry_sent scenario=%s device=%s protocol=%s protocol_device_id=%s message_type=location_report message_id=0x0200 cycle=%d point=%d lat=%.6f lng=%.6f speed=%.1f alarms=%v", scenario.Name, device.Name, device.Protocol, identity, cycle, index+1, point.Latitude, point.Longitude, point.Speed, point.Alarms)

		if _, ok := reconnectAfter[index+1]; ok {
			reportInterval = currentReportInterval(session, reportInterval)
			log.Printf("event=device_offline_gap scenario=%s device=%s protocol=%s cycle=%d disconnect_after_point=%d offline_for=%s", scenario.Name, device.Name, device.Protocol, cycle, index+1, device.OfflineDuration.Duration)
			if err := session.Close(); err != nil {
				return fmt.Errorf("close before reconnect: %w", err)
			}
			session = nil
			if err := wait(ctx, scaled(device.OfflineDuration.Duration, e.timeScale)); err != nil {
				return err
			}
			session, err = e.connectJTT808(ctx, gateway, identity, device)
			if err != nil {
				return fmt.Errorf("reconnect after point %d: %w", index+1, err)
			}
			session.SetReportInterval(reportInterval)
			if err := session.SendHeartbeat(ctx); err != nil {
				return fmt.Errorf("heartbeat after reconnect point %d: %w", index+1, err)
			}
		}
	}
	return nil
}

type reportIntervalSession interface {
	ReportInterval() time.Duration
}

func currentReportInterval(session reportIntervalSession, fallback time.Duration) time.Duration {
	if session == nil {
		return fallback
	}
	if interval := session.ReportInterval(); interval > 0 {
		return interval
	}
	return fallback
}

func (e *deviceExecutor) connectJTT808(ctx context.Context, gateway simulatorconfig.Gateway, identity string, device simulatorconfig.Device) (cliJTT808Session, error) {
	port := gateway.Ports["jtt808"]
	dial := e.dialJTT808
	if dial == nil {
		dial = func(ctx context.Context, opts jtt808client.Options) (cliJTT808Session, error) {
			return jtt808client.Dial(ctx, opts)
		}
	}
	return dial(ctx, jtt808client.Options{
		Host: gateway.Host, Port: port, Identity: identity,
		CredentialCache:   e.credentialCache,
		ConnectTimeout:    gateway.ConnectTimeout.Duration,
		AckTimeout:        gateway.AckTimeout.Duration,
		HeartbeatInterval: time.Hour,
		ReportInterval:    device.Interval.Duration,
	})
}

func (e *deviceExecutor) reconnectAndSendJTT808(ctx context.Context, gateway simulatorconfig.Gateway, identity string, device simulatorconfig.Device, interval time.Duration, point simulatorconfig.Point) (cliJTT808Session, error) {
	backoffs := e.reconnectBackoffs
	if len(backoffs) == 0 {
		backoffs = []time.Duration{250 * time.Millisecond, 500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second}
	}
	var lastErr error
	for _, delay := range backoffs {
		if err := wait(ctx, delay); err != nil {
			return nil, err
		}
		session, err := e.connectJTT808(ctx, gateway, identity, device)
		if err != nil {
			lastErr = err
			continue
		}
		session.SetReportInterval(interval)
		if err := session.SendHeartbeat(ctx); err != nil {
			lastErr = err
			_ = session.Close()
			continue
		}
		if err := session.SendLocation(ctx, point); err != nil {
			lastErr = err
			_ = session.Close()
			continue
		}
		return session, nil
	}
	return nil, fmt.Errorf("gateway reconnect attempts exhausted: %w", lastErr)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func sendJTT808Location(conn net.Conn, phone string, point simulatorconfig.Point, ackTimeout time.Duration, reportInterval *time.Duration) error {
	frame, err := jtt808.EncodeLocationReportWithOptions(phone, point.Latitude, point.Longitude, point.Speed, point.Heading, point.Altitude, telemetryTimestamp(point), jtt808LocationOptions(point))
	if err != nil {
		return err
	}
	if err := writeAll(conn, frame); err != nil {
		return err
	}
	return readJTT808Ack(conn, phone, &point, reportInterval, ackTimeout, 0x8001)
}

func sendJTT808Heartbeat(conn net.Conn, phone string, ackTimeout time.Duration) error {
	frame, err := jtt808.EncodeHeartbeat(phone)
	if err != nil {
		return err
	}
	if err := writeAll(conn, frame); err != nil {
		return err
	}
	return readJTT808Ack(conn, phone, nil, nil, ackTimeout, 0x8001)
}

func readJTT808Ack(conn net.Conn, phone string, currentPoint *simulatorconfig.Point, reportInterval *time.Duration, timeout time.Duration, expectedIDs ...uint16) error {
	deadline := time.Now().Add(timeout)
	for {
		if err := conn.SetReadDeadline(deadline); err != nil {
			return err
		}
		frame, err := (&jtt808.Codec{}).Decode(conn)
		if err != nil {
			return err
		}
		if frame.MessageID == 0x8201 {
			if err := respondJTT808PositionQuery(conn, phone, currentPoint); err != nil {
				return err
			}
			continue
		}
		if frame.MessageID == 0x8103 {
			if err := respondJTT808SetParams(conn, phone, frame, reportInterval); err != nil {
				return err
			}
			continue
		}
		for _, expectedID := range expectedIDs {
			if frame.MessageID == expectedID {
				if frame.MessageID != 0x8001 {
					return nil
				}
				if len(frame.Raw) < 5 {
					return fmt.Errorf("ack body too short: %d", len(frame.Raw))
				}
				ackMsgID := binary.BigEndian.Uint16(frame.Raw[2:4])
				result := uint16(frame.Raw[4])
				if ackMsgID == 0x0201 {
					continue
				}
				if result != 0 {
					return fmt.Errorf("ack for 0x%04X failed with result=%d", ackMsgID, result)
				}
				return nil
			}
		}
		return fmt.Errorf("unexpected ack message 0x%04X", frame.MessageID)
	}
}

func respondJTT808PositionQuery(conn net.Conn, phone string, currentPoint *simulatorconfig.Point) error {
	point := defaultJTT808CommandPoint()
	if currentPoint != nil {
		point = *currentPoint
	}
	frame, err := jtt808.EncodeLocationReportWithOptions(phone, point.Latitude, point.Longitude, point.Speed, point.Heading, point.Altitude, time.Now().UTC(), jtt808LocationOptions(point))
	if err != nil {
		return err
	}
	if err := writeAll(conn, frame); err != nil {
		return err
	}
	log.Printf("event=command_received protocol=jtt808 protocol_device_id=%s command=0x8201 response=0x0201 lat=%.6f lng=%.6f", maskIdentity(phone), point.Latitude, point.Longitude)
	return nil
}

func respondJTT808SetParams(conn net.Conn, phone string, frame *protocol.Frame, reportInterval *time.Duration) error {
	intervalSeconds, ok := parseJTT808ReportInterval(frame.Raw)
	if ok && reportInterval != nil {
		oldInterval := *reportInterval
		*reportInterval = time.Duration(intervalSeconds) * time.Second
		log.Printf("event=command_received protocol=jtt808 protocol_device_id=%s command=0x8103 param=interval_seconds old=%s new=%s", maskIdentity(phone), oldInterval, *reportInterval)
	} else {
		log.Printf("event=command_received protocol=jtt808 protocol_device_id=%s command=0x8103 param=interval_seconds unavailable", maskIdentity(phone))
	}
	ack, err := jtt808.EncodeTerminalUniversalResponse(phone, frame.SeqNum, 0x8103, 0)
	if err != nil {
		return err
	}
	return writeAll(conn, ack)
}

func parseJTT808ReportInterval(raw []byte) (int, bool) {
	if len(raw) < 1 {
		return 0, false
	}
	count := int(raw[0])
	offset := 1
	for i := 0; i < count && offset+5 <= len(raw); i++ {
		paramID := binary.BigEndian.Uint32(raw[offset : offset+4])
		offset += 4
		itemLen := int(raw[offset])
		offset++
		if offset+itemLen > len(raw) {
			return 0, false
		}
		value := raw[offset : offset+itemLen]
		offset += itemLen
		if paramID == 0x0029 && itemLen == 4 {
			return int(binary.BigEndian.Uint32(value)), true
		}
	}
	return 0, false
}

func defaultJTT808CommandPoint() simulatorconfig.Point {
	return simulatorconfig.Point{
		Latitude:  31.230416,
		Longitude: 121.473701,
		Speed:     0,
		Heading:   0,
		Altitude:  0,
	}
}

func jtt808LocationOptions(point simulatorconfig.Point) jtt808.LocationOptions {
	status := uint32(0)
	if point.Ignition == nil || *point.Ignition {
		status = 0x01
	}
	return jtt808.LocationOptions{
		AlarmFlag:   jtt808AlarmFlag(point.Alarms),
		Status:      status,
		Odometer:    point.Odometer,
		FuelLevel:   point.FuelLevel,
		Temperature: point.Temperature,
		Satellites:  point.Satellites,
	}
}

func jtt808AlarmFlag(alarms []string) uint32 {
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

func teltonikaHandshake(conn net.Conn, imei string, ackTimeout time.Duration) error {
	if err := writeAll(conn, binary.BigEndian.AppendUint16(nil, uint16(len(imei)))); err != nil {
		return fmt.Errorf("write imei length: %w", err)
	}
	if err := writeAll(conn, []byte(imei)); err != nil {
		return fmt.Errorf("write imei: %w", err)
	}
	if err := conn.SetReadDeadline(time.Now().Add(ackTimeout)); err != nil {
		return err
	}
	var response [1]byte
	if _, err := io.ReadFull(conn, response[:]); err != nil {
		return fmt.Errorf("read accept: %w", err)
	}
	if response[0] != 0x01 {
		return fmt.Errorf("device rejected: 0x%02X", response[0])
	}
	return nil
}

func sendTeltonikaAVL(conn net.Conn, point simulatorconfig.Point, ackTimeout time.Duration) error {
	data := []byte{0x08, 0x01}
	data = binary.BigEndian.AppendUint64(data, uint64(telemetryTimestamp(point).UnixMilli()))
	data = append(data, 1)
	data = binary.BigEndian.AppendUint32(data, uint32(int32(point.Longitude*1e7)))
	data = binary.BigEndian.AppendUint32(data, uint32(int32(point.Latitude*1e7)))
	data = binary.BigEndian.AppendUint16(data, uint16(point.Altitude))
	data = binary.BigEndian.AppendUint16(data, uint16(point.Heading))
	data = append(data, 12)
	data = binary.BigEndian.AppendUint16(data, uint16(point.Speed))
	data = append(data, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	data = append(data, 0x01)

	packet := binary.BigEndian.AppendUint32(nil, 0)
	packet = binary.BigEndian.AppendUint32(packet, uint32(len(data)))
	packet = append(packet, data...)
	packet = binary.BigEndian.AppendUint32(packet, crc32.ChecksumIEEE(data))
	if err := writeAll(conn, packet); err != nil {
		return err
	}
	if err := conn.SetReadDeadline(time.Now().Add(ackTimeout)); err != nil {
		return err
	}
	var response [4]byte
	if _, err := io.ReadFull(conn, response[:]); err != nil {
		return fmt.Errorf("read AVL ack: %w", err)
	}
	if count := binary.BigEndian.Uint32(response[:]); count != 1 {
		return fmt.Errorf("AVL ack record count = %d, want 1", count)
	}
	return nil
}

func telemetryTimestamp(point simulatorconfig.Point) time.Time {
	if point.Timestamp != nil {
		return point.Timestamp.UTC()
	}
	return time.Now().UTC()
}

func writeAll(conn net.Conn, data []byte) error {
	for len(data) > 0 {
		n, err := conn.Write(data)
		if err != nil {
			return err
		}
		data = data[n:]
	}
	return nil
}

func wait(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func scaled(duration time.Duration, scale float64) time.Duration {
	if scale <= 0 {
		return duration
	}
	return time.Duration(float64(duration) / scale)
}

func maskIdentity(identity string) string {
	if len(identity) <= 4 {
		return "****"
	}
	return "****" + identity[len(identity)-4:]
}

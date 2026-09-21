package integration

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/credential"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt808"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/teltonikafmb"
	"github.com/openfms-hub/open-fms/internal/gateway/session"
)

type testCredentialStore struct {
	mu      sync.Mutex
	digests map[credential.Scope][]byte
}

func newJTT808Codec() *jtt808.Codec {
	return &jtt808.Codec{CredentialStore: &testCredentialStore{digests: make(map[credential.Scope][]byte)}, TenantID: "test", RegistrationMode: "open", CredentialTTL: time.Hour, CredentialCapacity: 100}
}

func (s *testCredentialStore) Create(_ context.Context, scope credential.Scope, digest []byte, _ time.Duration, _ int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.digests[scope]; exists {
		return credential.ErrExists
	}
	s.digests[scope] = append([]byte(nil), digest...)
	return nil
}
func (s *testCredentialStore) Lookup(_ context.Context, scope credential.Scope) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	digest, exists := s.digests[scope]
	if !exists {
		return nil, credential.ErrNotFound
	}
	return append([]byte(nil), digest...), nil
}
func (s *testCredentialStore) Delete(_ context.Context, scope credential.Scope) error {
	s.mu.Lock()
	delete(s.digests, scope)
	s.mu.Unlock()
	return nil
}

func TestJTT808FullFlow(t *testing.T) {
	codec := newJTT808Codec()
	mgr := session.NewManager()

	var mu sync.Mutex
	var events []any

	srv := &mockServer{
		codec:   codec,
		manager: mgr,
		onEvent: func(deviceID string, evt any) {
			if evt == nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			events = append(events, evt)
		},
	}

	connA, connB := net.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- srv.handleConnection(connB)
	}()

	phone := "012345678901"

	performJTT808Handshake(t, connA, phone)

	time.Sleep(100 * time.Millisecond)

	loc, err := jtt808.EncodeLocationReport(phone, 39.912345, 116.407123, 35.5, 180.0, 50.0, time.Date(2026, 6, 24, 10, 30, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("encode location: %v", err)
	}
	if _, err := connA.Write(loc); err != nil {
		t.Fatalf("write location: %v", err)
	}

	readResponse(t, connA)

	time.Sleep(200 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	telemetryCount := 0
	for _, evt := range events {
		if tel, ok := evt.(*protocol.NormalizedTelemetry); ok {
			telemetryCount++
			if tel.DeviceID != phone {
				t.Fatalf("device ID: got %s, want %s", tel.DeviceID, phone)
			}
			if tel.Latitude < 39.91 || tel.Latitude > 39.92 {
				t.Fatalf("latitude: got %f", tel.Latitude)
			}
			if tel.Longitude < 116.40 || tel.Longitude > 116.41 {
				t.Fatalf("longitude: got %f", tel.Longitude)
			}
		}
	}
	if telemetryCount != 1 {
		t.Fatalf("expected 1 telemetry event, got %d (total events: %d)", telemetryCount, len(events))
	}

	connA.Close()
	<-done
}

func TestJTT808MultipleLocationReports(t *testing.T) {
	codec := newJTT808Codec()
	mgr := session.NewManager()

	var mu sync.Mutex
	var telemetryCount int

	srv := &mockServer{
		codec:   codec,
		manager: mgr,
		onEvent: func(deviceID string, evt any) {
			if evt == nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if _, ok := evt.(*protocol.NormalizedTelemetry); ok {
				telemetryCount++
			}
		},
	}

	connA, connB := net.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- srv.handleConnection(connB)
	}()

	phone := "012345678901"

	performJTT808Handshake(t, connA, phone)

	time.Sleep(50 * time.Millisecond)

	for i := 0; i < 3; i++ {
		loc, _ := jtt808.EncodeLocationReport(phone,
			39.91+float64(i)*0.001,
			116.40+float64(i)*0.001,
			30+float64(i)*5,
			90, 50, time.Now())
		connA.Write(loc)
		readResponse(t, connA)
	}

	time.Sleep(300 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if telemetryCount != 3 {
		t.Fatalf("expected 3 telemetry events, got %d", telemetryCount)
	}

	connA.Close()
	<-done
}

func TestJTT808HeartbeatNoOp(t *testing.T) {
	codec := newJTT808Codec()
	mgr := session.NewManager()

	var mu sync.Mutex
	var eventCount int

	srv := &mockServer{
		codec:   codec,
		manager: mgr,
		onEvent: func(deviceID string, evt any) {
			if evt == nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			eventCount++
		},
	}

	connA, connB := net.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- srv.handleConnection(connB)
	}()

	phone := "012345678901"

	performJTT808Handshake(t, connA, phone)

	time.Sleep(50 * time.Millisecond)

	hb, _ := jtt808.EncodeHeartbeat(phone)
	connA.Write(hb)
	readResponse(t, connA)

	time.Sleep(200 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if eventCount != 0 {
		t.Fatalf("heartbeat should not produce events, got %d", eventCount)
	}

	connA.Close()
	<-done
}

func TestTeltonikaFMBFullFlow(t *testing.T) {
	codec := &teltonikafmb.Codec{}
	mgr := session.NewManager()

	var mu sync.Mutex
	var events []any

	srv := &mockServer{
		codec:   codec,
		manager: mgr,
		onEvent: func(deviceID string, evt any) {
			if evt == nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			events = append(events, evt)
		},
	}

	connA, connB := net.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- srv.handleConnection(connB)
	}()

	imei := "123456789012345"

	imeiBuf := []byte(imei)
	lenBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBuf, uint16(len(imeiBuf)))
	connA.Write(append(lenBuf, imeiBuf...))

	resp := make([]byte, 1)
	connA.SetReadDeadline(time.Now().Add(5 * time.Second))
	io.ReadFull(connA, resp)
	if resp[0] != 0x01 {
		t.Fatalf("expected accept (0x01), got 0x%02X", resp[0])
	}

	time.Sleep(50 * time.Millisecond)

	avlPacket := buildTeltonikaAVLPacket(t, imei, 39.912345, 116.407123, 35.5, 180.0, 50.0)
	if _, err := connA.Write(avlPacket); err != nil {
		t.Fatalf("write AVL: %v", err)
	}

	ackBuf := make([]byte, 4)
	connA.SetReadDeadline(time.Now().Add(5 * time.Second))
	io.ReadFull(connA, ackBuf)
	ackCount := binary.BigEndian.Uint32(ackBuf)
	if ackCount != 1 {
		t.Fatalf("expected ack count 1, got %d", ackCount)
	}

	time.Sleep(300 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	telemetryCount := 0
	for _, evt := range events {
		telSlice, ok := evt.([]protocol.NormalizedTelemetry)
		if !ok {
			continue
		}
		telemetryCount += len(telSlice)
		for _, tel := range telSlice {
			if tel.DeviceID != imei {
				t.Fatalf("device ID: got %s, want %s", tel.DeviceID, imei)
			}
			if tel.Latitude < 39.91 || tel.Latitude > 39.92 {
				t.Fatalf("latitude: got %f", tel.Latitude)
			}
			if tel.Longitude < 116.40 || tel.Longitude > 116.41 {
				t.Fatalf("longitude: got %f", tel.Longitude)
			}
		}
	}
	if telemetryCount != 1 {
		t.Fatalf("expected 1 telemetry event, got %d", telemetryCount)
	}

	connA.Close()
	<-done
}

type mockServer struct {
	codec   protocol.Codec
	manager *session.Manager
	onEvent func(deviceID string, evt any)
}

func (s *mockServer) handleConnection(conn net.Conn) error {
	defer conn.Close()

	sess, err := s.codec.Handshake(conn)
	if err != nil {
		return err
	}
	s.manager.Register(sess)
	defer s.manager.Unregister(sess.Protocol, sess.DeviceID)

	reader := io.Reader(conn)
	for {
		frame, err := s.codec.Decode(reader)
		if err != nil {
			return err
		}
		if frame.DeviceID == "" {
			frame.DeviceID = sess.DeviceID
		}

		if ack, _ := s.codec.EncodeAck(frame); ack != nil {
			if _, err := conn.Write(ack); err != nil {
				return err
			}
		}

		normalized, err := s.codec.Normalize(frame)
		if err != nil {
			continue
		}

		if s.onEvent != nil {
			s.onEvent(sess.DeviceID, normalized)
		}
	}
}

func readResponse(t *testing.T, conn net.Conn) {
	t.Helper()
	buf := make([]byte, 1024)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, err := conn.Read(buf)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
}

func performJTT808Handshake(t *testing.T, conn net.Conn, phone string) {
	t.Helper()
	codec := &jtt808.Codec{}
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	defer conn.SetDeadline(time.Time{})
	registration, err := jtt808.EncodeRegistration(phone)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(registration); err != nil {
		t.Fatal(err)
	}
	registrationAck, err := codec.Decode(conn)
	if err != nil {
		t.Fatalf("decode registration response: %v", err)
	}
	if registrationAck.MessageID != 0x8100 || len(registrationAck.Raw) <= 3 || registrationAck.Raw[2] != 0 {
		t.Fatalf("invalid registration response: %+v body=%x", registrationAck, registrationAck.Raw)
	}
	authentication, err := jtt808.EncodeAuth(phone, string(registrationAck.Raw[3:]))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(authentication); err != nil {
		t.Fatal(err)
	}
	authAck, err := codec.Decode(conn)
	if err != nil {
		t.Fatalf("decode authentication response: %v", err)
	}
	if authAck.MessageID != 0x8001 || len(authAck.Raw) != 5 || authAck.Raw[4] != 0 {
		t.Fatalf("invalid authentication response: %+v body=%x", authAck, authAck.Raw)
	}
}

func buildTeltonikaAVLPacket(t *testing.T, imei string, lat, lng, speed, heading, altitude float64) []byte {
	t.Helper()

	codecID := byte(0x08)
	recordCount := byte(1)

	var data []byte
	data = append(data, codecID)
	data = append(data, recordCount)

	ts := time.Now().UnixMilli()
	tsBuf := make([]byte, 8)
	binary.BigEndian.PutUint64(tsBuf, uint64(ts))
	data = append(data, tsBuf...)

	data = append(data, 1)

	lonBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lonBuf, uint32(int32(lng*1e7)))
	data = append(data, lonBuf...)

	latBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(latBuf, uint32(int32(lat*1e7)))
	data = append(data, latBuf...)

	altBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(altBuf, uint16(int16(altitude)))
	data = append(data, altBuf...)

	angBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(angBuf, uint16(int16(heading)))
	data = append(data, angBuf...)

	data = append(data, byte(12))

	spdBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(spdBuf, uint16(int16(speed)))
	data = append(data, spdBuf...)

	data = append(data, 0, 0)
	data = append(data, 0)
	data = append(data, 0)
	data = append(data, 0)
	data = append(data, 0)

	data = append(data, recordCount)

	pkt := make([]byte, 0, 4+4+len(data)+4)
	pkt = binary.BigEndian.AppendUint32(pkt, 0)
	pkt = binary.BigEndian.AppendUint32(pkt, uint32(len(data)))
	pkt = append(pkt, data...)

	crc := crc32IEEE(data)
	pkt = binary.BigEndian.AppendUint32(pkt, crc)

	return pkt
}

func crc32IEEE(data []byte) uint32 {
	crc := uint32(0xFFFFFFFF)
	for _, b := range data {
		crc ^= uint32(b)
		for i := 0; i < 8; i++ {
			if crc&1 != 0 {
				crc = (crc >> 1) ^ 0xEDB88320
			} else {
				crc >>= 1
			}
		}
	}
	return crc ^ 0xFFFFFFFF
}

package jtt808client

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/credential"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt808"
	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
	"github.com/openfms-hub/open-fms/internal/simulator/credentialfile"
)

type memoryCredentialStore struct {
	mu            sync.Mutex
	digests       map[credential.Scope][]byte
	createBarrier chan struct{}
	createCount   int
}

func newMemoryCredentialStore() *memoryCredentialStore {
	return &memoryCredentialStore{digests: make(map[credential.Scope][]byte)}
}

func newBarrierCredentialStore() *memoryCredentialStore {
	return &memoryCredentialStore{digests: make(map[credential.Scope][]byte), createBarrier: make(chan struct{})}
}

func (s *memoryCredentialStore) Create(_ context.Context, scope credential.Scope, digest []byte, _ time.Duration, _ int) error {
	s.mu.Lock()
	if s.createBarrier != nil {
		s.createCount++
		if s.createCount == 2 {
			close(s.createBarrier)
		}
		barrier := s.createBarrier
		s.mu.Unlock()
		<-barrier
		s.mu.Lock()
	}
	defer s.mu.Unlock()
	if _, exists := s.digests[scope]; exists {
		return credential.ErrExists
	}
	s.digests[scope] = append([]byte(nil), digest...)
	return nil
}
func (s *memoryCredentialStore) Lookup(_ context.Context, scope credential.Scope) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	digest, ok := s.digests[scope]
	if !ok {
		return nil, credential.ErrNotFound
	}
	return append([]byte(nil), digest...), nil
}
func (s *memoryCredentialStore) Delete(_ context.Context, scope credential.Scope) error {
	s.mu.Lock()
	delete(s.digests, scope)
	s.mu.Unlock()
	return nil
}

func testGatewayCodec(store credential.Store) *jtt808.Codec {
	return &jtt808.Codec{CredentialStore: store, TenantID: "test", RegistrationMode: "open", CredentialTTL: time.Hour, CredentialCapacity: 100}
}

func testCredentialCache(t *testing.T) *credentialfile.Store {
	t.Helper()
	store, err := credentialfile.New(filepath.Join(t.TempDir(), "credentials"))
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestSessionUsesWireProtocolAndRespondsToPositionQuery(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverDone := make(chan error, 1)
	credentialStore := newMemoryCredentialStore()
	credentialCache := testCredentialCache(t)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverDone <- err
			return
		}
		defer conn.Close()
		codec := testGatewayCodec(credentialStore)
		if _, err := codec.Handshake(conn); err != nil {
			serverDone <- err
			return
		}
		location, err := codec.Decode(conn)
		if err != nil {
			serverDone <- err
			return
		}
		if location.MessageID != 0x0200 {
			serverDone <- &unexpectedMessageError{got: location.MessageID, want: 0x0200}
			return
		}
		ack, _ := codec.EncodeAck(location)
		if _, err := conn.Write(ack); err != nil {
			serverDone <- err
			return
		}
		query, err := codec.Encode(protocol.Command{DeviceID: "13800001002", Type: protocol.CmdPositionQuery})
		if err != nil {
			serverDone <- err
			return
		}
		if _, err := conn.Write(query); err != nil {
			serverDone <- err
			return
		}
		response, err := codec.Decode(conn)
		if err != nil {
			serverDone <- err
			return
		}
		if response.MessageID != 0x0201 {
			serverDone <- &unexpectedMessageError{got: response.MessageID, want: 0x0201}
			return
		}
		ack, _ = codec.EncodeAck(response)
		_, err = conn.Write(ack)
		serverDone <- err
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	var mu sync.Mutex
	var events []Event
	session, err := Dial(context.Background(), Options{
		Host: "127.0.0.1", Port: port, Identity: "13800001002",
		CredentialCache: credentialCache,
		AckTimeout:      time.Second, HeartbeatInterval: time.Hour,
		OnEvent: func(event Event) { mu.Lock(); events = append(events, event); mu.Unlock() },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if err := session.SendLocation(context.Background(), simulatorconfig.Point{Latitude: 31.2, Longitude: 121.4, Speed: 30}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-serverDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("gateway fixture did not complete")
	}
	eventDeadline := time.Now().Add(time.Second)
	for {
		mu.Lock()
		complete := containsEvent(events, "gateway_to_device", "0x8201") && containsEvent(events, "device_to_gateway", "0x0201")
		observed := append([]Event(nil), events...)
		mu.Unlock()
		if complete {
			break
		}
		if time.Now().After(eventDeadline) {
			t.Fatalf("position query exchange not recorded: %+v", observed)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestSessionRespondsToAdditionalPlatformCommands(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverDone := make(chan error, 1)
	credentialStore := newMemoryCredentialStore()
	credentialCache := testCredentialCache(t)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverDone <- err
			return
		}
		defer conn.Close()
		codec := testGatewayCodec(credentialStore)
		if _, err := codec.Handshake(conn); err != nil {
			serverDone <- err
			return
		}

		if err := writeCommand(conn, codec, protocol.Command{DeviceID: "13800001002", Type: protocol.CmdQueryParams}); err != nil {
			serverDone <- err
			return
		}
		queryResponse, err := codec.Decode(conn)
		if err != nil {
			serverDone <- err
			return
		}
		if queryResponse.MessageID != 0x0104 {
			serverDone <- &unexpectedMessageError{got: queryResponse.MessageID, want: 0x0104}
			return
		}
		if len(queryResponse.Raw) < 3 || binary.BigEndian.Uint16(queryResponse.Raw[0:2]) != 0 || queryResponse.Raw[2] == 0 {
			serverDone <- &unexpectedBodyError{message: "invalid parameter query response body"}
			return
		}
		initialParams := parseParameterResponse(queryResponse.Raw)
		if got := uint32Param(initialParams[0x0029]); got != 10 {
			serverDone <- &unexpectedBodyError{message: "initial interval parameter was not reported"}
			return
		}

		if err := writeCommand(conn, codec, protocol.Command{DeviceID: "13800001002", Type: protocol.CmdSetParams, Params: map[string]any{
			"interval_seconds":   12,
			"heartbeat_interval": 30,
			"server_ip":          "gw.local",
			"server_port":        7611,
			"apn":                "cmnet",
		}}); err != nil {
			serverDone <- err
			return
		}
		if err := expectTerminalAck(conn, codec, 0x8103); err != nil {
			serverDone <- err
			return
		}
		if err := writeCommand(conn, codec, protocol.Command{DeviceID: "13800001002", Type: protocol.CmdQueryParams}); err != nil {
			serverDone <- err
			return
		}
		updatedResponse, err := codec.Decode(conn)
		if err != nil {
			serverDone <- err
			return
		}
		updatedParams := parseParameterResponse(updatedResponse.Raw)
		if got := uint32Param(updatedParams[0x0029]); got != 12 {
			serverDone <- &unexpectedBodyError{message: "updated interval parameter was not reported"}
			return
		}
		if string(updatedParams[0x0003]) != "gw.local" || string(updatedParams[0x0005]) != "cmnet" {
			serverDone <- &unexpectedBodyError{message: "updated string parameters were not reported"}
			return
		}

		querySpecific, err := encodePlatformMessage(0x8106, "13800001002", []byte{2, 0, 0, 0, 0x29, 0, 0, 0, 0x03})
		if err != nil {
			serverDone <- err
			return
		}
		if _, err := conn.Write(querySpecific); err != nil {
			serverDone <- err
			return
		}
		specificResponse, err := codec.Decode(conn)
		if err != nil {
			serverDone <- err
			return
		}
		specificParams := parseParameterResponse(specificResponse.Raw)
		if len(specificParams) != 2 || uint32Param(specificParams[0x0029]) != 12 || string(specificParams[0x0003]) != "gw.local" {
			serverDone <- &unexpectedBodyError{message: "specific query response did not include expected parameters"}
			return
		}

		if err := writeCommand(conn, codec, protocol.Command{DeviceID: "13800001002", Type: protocol.CmdReboot}); err != nil {
			serverDone <- err
			return
		}
		if err := expectTerminalAck(conn, codec, 0x8105); err != nil {
			serverDone <- err
			return
		}

		if err := writeCommand(conn, codec, protocol.Command{DeviceID: "13800001002", Type: protocol.CmdAlarmConfirm}); err != nil {
			serverDone <- err
			return
		}
		serverDone <- expectTerminalAck(conn, codec, 0x8203)
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	var mu sync.Mutex
	var events []Event
	session, err := Dial(context.Background(), Options{
		Host: "127.0.0.1", Port: port, Identity: "13800001002",
		CredentialCache: credentialCache,
		AckTimeout:      time.Second, HeartbeatInterval: time.Hour, ReportInterval: 10 * time.Second,
		OnEvent: func(event Event) { mu.Lock(); events = append(events, event); mu.Unlock() },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	select {
	case err := <-serverDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("gateway fixture did not complete")
	}

	eventDeadline := time.Now().Add(time.Second)
	for {
		mu.Lock()
		complete := containsEvent(events, "gateway_to_device", "0x8104") &&
			containsEvent(events, "device_to_gateway", "0x0104") &&
			containsEvent(events, "gateway_to_device", "0x8106") &&
			containsEvent(events, "gateway_to_device", "0x8105") &&
			containsEvent(events, "gateway_to_device", "0x8203") &&
			countEvents(events, "device_to_gateway", "0x0001") >= 2
		observed := append([]Event(nil), events...)
		mu.Unlock()
		if complete {
			break
		}
		if time.Now().After(eventDeadline) {
			t.Fatalf("additional platform command exchanges not recorded: %+v", observed)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestDialReusesCachedCredentialForDirectAuthentication(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverStore := newMemoryCredentialStore()
	cache := testCredentialCache(t)
	port := listener.Addr().(*net.TCPAddr).Port
	key := CredentialKey("127.0.0.1", port, "13800001002")
	token := "abcdefghijklmnopqrstuvwxyzABCDEFGH123456789"
	digest := sha256.Sum256([]byte(token))
	if err := serverStore.Create(context.Background(), credential.Scope{TenantID: "test", Protocol: "jtt808", Identity: "13800001002"}, digest[:], time.Hour, 100); err != nil {
		t.Fatal(err)
	}
	if err := cache.Store(context.Background(), key, token); err != nil {
		t.Fatal(err)
	}
	serverDone := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverDone <- err
			return
		}
		defer conn.Close()
		_, err = testGatewayCodec(serverStore).Handshake(conn)
		serverDone <- err
	}()
	session, err := Dial(context.Background(), Options{Host: "127.0.0.1", Port: port, Identity: "13800001002", CredentialCache: cache, AckTimeout: time.Second, HeartbeatInterval: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if err := <-serverDone; err != nil {
		t.Fatal(err)
	}
}

func TestDialFallsBackToRegistrationAfterCachedCredentialRejected(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverStore := newMemoryCredentialStore()
	cache := testCredentialCache(t)
	port := listener.Addr().(*net.TCPAddr).Port
	key := CredentialKey("127.0.0.1", port, "13800001002")
	stale := "stale-token"
	if err := cache.Store(context.Background(), key, stale); err != nil {
		t.Fatal(err)
	}
	serverDone := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverDone <- err
			return
		}
		first, err := (&jtt808.Codec{}).Decode(conn)
		if err != nil {
			_ = conn.Close()
			serverDone <- err
			return
		}
		if first.MessageID != 0x0102 {
			_ = conn.Close()
			serverDone <- &unexpectedMessageError{got: first.MessageID, want: 0x0102}
			return
		}
		body := binary.BigEndian.AppendUint16(nil, first.SeqNum)
		body = binary.BigEndian.AppendUint16(body, 0x0102)
		body = append(body, 1)
		ack, err := encodePlatformMessage(0x8001, first.DeviceID, body)
		if err == nil {
			_, err = conn.Write(ack)
		}
		_ = conn.Close()
		if err != nil {
			serverDone <- err
			return
		}

		conn, err = listener.Accept()
		if err != nil {
			serverDone <- err
			return
		}
		defer conn.Close()
		_, err = testGatewayCodec(serverStore).Handshake(conn)
		serverDone <- err
	}()

	session, err := Dial(context.Background(), Options{
		Host: "127.0.0.1", Port: port, Identity: "13800001002",
		CredentialCache: cache, AckTimeout: time.Second, HeartbeatInterval: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if err := <-serverDone; err != nil {
		t.Fatal(err)
	}
	if got, err := cache.Load(context.Background(), key); err != nil || got == stale || got == "" {
		t.Fatalf("cache was not refreshed after rejected credential: %q, %v", got, err)
	}
}

func TestDialRejectsBadAuthWithoutOverwritingCache(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverStore := newMemoryCredentialStore()
	cache := testCredentialCache(t)
	port := listener.Addr().(*net.TCPAddr).Port
	key := CredentialKey("127.0.0.1", port, "13800001002")
	good := "abcdefghijklmnopqrstuvwxyzABCDEFGH123456789"
	digest := sha256.Sum256([]byte(good))
	scope := credential.Scope{TenantID: "test", Protocol: "jtt808", Identity: "13800001002"}
	if err := serverStore.Create(context.Background(), scope, digest[:], time.Hour, 100); err != nil {
		t.Fatal(err)
	}
	if err := cache.Store(context.Background(), key, good); err != nil {
		t.Fatal(err)
	}
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			defer conn.Close()
			_, _ = testGatewayCodec(serverStore).Handshake(conn)
		}
	}()
	_, err = Dial(context.Background(), Options{Host: "127.0.0.1", Port: port, Identity: "13800001002", AuthToken: "bad-auth", CredentialCache: cache, AckTimeout: time.Second})
	if err == nil {
		t.Fatal("expected bad authentication to fail")
	}
	got, loadErr := cache.Load(context.Background(), key)
	if loadErr != nil || got != good {
		t.Fatalf("cached credential changed: %q, %v", got, loadErr)
	}
}

func TestConcurrentRegistrationRedialFailureDoesNotPanic(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	cache := testCredentialCache(t)
	serverDone := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverDone <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(time.Second))
		request, err := (&jtt808.Codec{}).Decode(conn)
		if err != nil {
			serverDone <- err
			return
		}
		_ = listener.Close()
		if err := cache.Store(context.Background(), CredentialKey("127.0.0.1", port, "13800001002"), "synthetic-winner"); err != nil {
			serverDone <- err
			return
		}
		body := binary.BigEndian.AppendUint16(nil, request.SeqNum)
		body = append(body, 3)
		wire, err := encodePlatformMessage(0x8100, request.DeviceID, body)
		if err == nil {
			_, err = conn.Write(wire)
		}
		serverDone <- err
	}()
	_, err = Dial(context.Background(), Options{Host: "127.0.0.1", Port: port, Identity: "13800001002", CredentialCache: cache, AckTimeout: time.Second})
	if err == nil || !strings.Contains(err.Error(), "reconnect") {
		t.Fatalf("expected redial failure, got %v", err)
	}
	if err := <-serverDone; err != nil {
		t.Fatal(err)
	}
}

func TestDialAcceptsOpaqueNonEmptyRegistrationCredentials(t *testing.T) {
	for _, token := range []string{"x", strings.Repeat("opaque-credential-", 30)} {
		t.Run(fmt.Sprintf("length_%d", len(token)), func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			port := listener.Addr().(*net.TCPAddr).Port
			cache := testCredentialCache(t)
			serverDone := make(chan error, 1)
			go func() {
				conn, acceptErr := listener.Accept()
				if acceptErr != nil {
					serverDone <- acceptErr
					return
				}
				defer conn.Close()
				codec := &jtt808.Codec{}
				registration, decodeErr := codec.Decode(conn)
				if decodeErr != nil {
					serverDone <- decodeErr
					return
				}
				body := binary.BigEndian.AppendUint16(nil, registration.SeqNum)
				body = append(body, 0)
				body = append(body, token...)
				response, encodeErr := encodePlatformMessage(0x8100, registration.DeviceID, body)
				if encodeErr == nil {
					_, encodeErr = conn.Write(response)
				}
				if encodeErr != nil {
					serverDone <- encodeErr
					return
				}
				authentication, decodeErr := codec.Decode(conn)
				if decodeErr != nil {
					serverDone <- decodeErr
					return
				}
				if authentication.MessageID != 0x0102 || string(authentication.Raw) != token {
					serverDone <- &unexpectedBodyError{message: "authentication did not use opaque credential"}
					return
				}
				ackBody := binary.BigEndian.AppendUint16(nil, authentication.SeqNum)
				ackBody = binary.BigEndian.AppendUint16(ackBody, 0x0102)
				ackBody = append(ackBody, 0)
				ack, encodeErr := encodePlatformMessage(0x8001, authentication.DeviceID, ackBody)
				if encodeErr == nil {
					_, encodeErr = conn.Write(ack)
				}
				serverDone <- encodeErr
			}()

			session, err := Dial(context.Background(), Options{Host: "127.0.0.1", Port: port, Identity: "13800001002", CredentialCache: cache, AckTimeout: time.Second, HeartbeatInterval: time.Hour})
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close()
			if err := <-serverDone; err != nil {
				t.Fatal(err)
			}
			key := CredentialKey("127.0.0.1", port, "13800001002")
			if cached, err := cache.Load(context.Background(), key); err != nil || cached != token {
				t.Fatalf("cached credential length=%d, err=%v", len(cached), err)
			}
		})
	}
}

func TestConcurrentFirstClientsShareWinnerCredentialAndLoserDoesNotReregister(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverStore := newBarrierCredentialStore()
	cache := testCredentialCache(t)
	port := listener.Addr().(*net.TCPAddr).Port

	serverErrors := make(chan error, 3)
	initialConnections := make(chan net.Conn, 2)
	go func() {
		for i := 0; i < 2; i++ {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				serverErrors <- acceptErr
				return
			}
			initialConnections <- conn
		}
		close(initialConnections)
	}()
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			session, err := Dial(context.Background(), Options{
				Host: "127.0.0.1", Port: port, Identity: "13800001002",
				CredentialCache: cache, AckTimeout: time.Second, HeartbeatInterval: time.Hour,
			})
			if session != nil {
				defer session.Close()
			}
			results <- err
		}()
	}
	close(start)
	var initial []net.Conn
	for conn := range initialConnections {
		initial = append(initial, conn)
	}
	for _, conn := range initial {
		go func(conn net.Conn) {
			defer conn.Close()
			_, handshakeErr := testGatewayCodec(serverStore).Handshake(conn)
			serverErrors <- handshakeErr
		}(conn)
	}
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			serverErrors <- acceptErr
			return
		}
		defer conn.Close()
		_, handshakeErr := testGatewayCodec(serverStore).Handshake(conn)
		serverErrors <- handshakeErr
	}()

	for i := 0; i < 2; i++ {
		if err := <-results; err != nil {
			t.Fatalf("Dial[%d]: %v", i, err)
		}
	}

	existsErrors := 0
	for i := 0; i < 3; i++ {
		err := <-serverErrors
		if errors.Is(err, credential.ErrExists) {
			existsErrors++
			continue
		}
		if err != nil {
			t.Fatalf("server handshake[%d]: %v", i, err)
		}
	}
	if existsErrors != 1 {
		t.Fatalf("duplicate registration count = %d, want 1", existsErrors)
	}
}

type unexpectedMessageError struct{ got, want uint16 }

func (e *unexpectedMessageError) Error() string { return "unexpected JT/T 808 message" }

type unexpectedBodyError struct{ message string }

func (e *unexpectedBodyError) Error() string { return e.message }

func writeCommand(conn net.Conn, codec *jtt808.Codec, cmd protocol.Command) error {
	data, err := codec.Encode(cmd)
	if err != nil {
		return err
	}
	_, err = conn.Write(data)
	return err
}

func expectTerminalAck(conn net.Conn, codec *jtt808.Codec, ackMsgID uint16) error {
	frame, err := codec.Decode(conn)
	if err != nil {
		return err
	}
	if frame.MessageID != 0x0001 {
		return &unexpectedMessageError{got: frame.MessageID, want: 0x0001}
	}
	if len(frame.Raw) < 5 || binary.BigEndian.Uint16(frame.Raw[2:4]) != ackMsgID || frame.Raw[4] != 0 {
		return &unexpectedBodyError{message: "invalid terminal ACK body"}
	}
	return nil
}

func parseParameterResponse(raw []byte) map[uint32][]byte {
	result := make(map[uint32][]byte)
	if len(raw) < 3 {
		return result
	}
	count, offset := int(raw[2]), 3
	for i := 0; i < count && offset+5 <= len(raw); i++ {
		paramID := binary.BigEndian.Uint32(raw[offset : offset+4])
		offset += 4
		itemLen := int(raw[offset])
		offset++
		if offset+itemLen > len(raw) {
			return result
		}
		result[paramID] = append([]byte(nil), raw[offset:offset+itemLen]...)
		offset += itemLen
	}
	return result
}

func uint32Param(raw []byte) uint32 {
	if len(raw) != 4 {
		return 0
	}
	return binary.BigEndian.Uint32(raw)
}

func encodePlatformMessage(messageID uint16, phone string, body []byte) ([]byte, error) {
	bcd, err := bcdPhone(phone)
	if err != nil {
		return nil, err
	}
	frame := make([]byte, 0, 4+len(bcd)+2+len(body)+1)
	frame = binary.BigEndian.AppendUint16(frame, messageID)
	frame = binary.BigEndian.AppendUint16(frame, uint16(len(body)&0x03FF))
	frame = append(frame, bcd...)
	frame = binary.BigEndian.AppendUint16(frame, 0)
	frame = append(frame, body...)
	frame = append(frame, xor(frame))
	return append([]byte{0x7e}, append(escapeFrame(frame), 0x7e)...), nil
}

func bcdPhone(phone string) ([]byte, error) {
	if len(phone) > 12 {
		return nil, &unexpectedBodyError{message: "phone too long"}
	}
	for len(phone) < 12 {
		phone = "0" + phone
	}
	result := make([]byte, 6)
	for i := range result {
		hi := phone[i*2] - '0'
		lo := phone[i*2+1] - '0'
		if hi > 9 || lo > 9 {
			return nil, &unexpectedBodyError{message: "phone must be numeric"}
		}
		result[i] = hi<<4 | lo
	}
	return result, nil
}

func xor(data []byte) byte {
	var result byte
	for _, b := range data {
		result ^= b
	}
	return result
}

func escapeFrame(data []byte) []byte {
	out := make([]byte, 0, len(data))
	for _, b := range data {
		switch b {
		case 0x7e:
			out = append(out, 0x7d, 0x02)
		case 0x7d:
			out = append(out, 0x7d, 0x01)
		default:
			out = append(out, b)
		}
	}
	return out
}

func containsEvent(events []Event, direction, messageID string) bool {
	for _, event := range events {
		if event.Direction == direction && event.MessageID == messageID {
			return true
		}
	}
	return false
}

func countEvents(events []Event, direction, messageID string) int {
	count := 0
	for _, event := range events {
		if event.Direction == direction && event.MessageID == messageID {
			count++
		}
	}
	return count
}

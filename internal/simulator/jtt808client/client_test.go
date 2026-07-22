package jtt808client

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt808"
	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
)

func TestSessionUsesWireProtocolAndRespondsToPositionQuery(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverDone := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverDone <- err
			return
		}
		defer conn.Close()
		codec := &jtt808.Codec{}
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
		AckTimeout: time.Second, HeartbeatInterval: time.Hour,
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

type unexpectedMessageError struct{ got, want uint16 }

func (e *unexpectedMessageError) Error() string { return "unexpected JT/T 808 message" }

func containsEvent(events []Event, direction, messageID string) bool {
	for _, event := range events {
		if event.Direction == direction && event.MessageID == messageID {
			return true
		}
	}
	return false
}

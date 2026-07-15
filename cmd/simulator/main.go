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

	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt808"
	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
	"github.com/openfms-hub/open-fms/internal/simulator/engine"
)

func main() {
	configPath := flag.String("config", "deploy/simulator/openfms-demo.yaml", "path to simulator YAML config")
	mode := flag.String("mode", "", "runtime mode override: ci-once or demo-loop")
	host := flag.String("host", "", "gateway host override")
	validateConfig := flag.Bool("validate-config", false, "validate configuration and exit without connecting")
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
		log.Printf("simulator config valid: mode=%s scenarios=%d", cfg.Runtime.Mode, len(cfg.Scenarios))
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("simulator starting: mode=%s scenarios=%d gateway=%s", cfg.Runtime.Mode, len(cfg.Scenarios), cfg.Gateway.Host)
	runner := &deviceExecutor{timeScale: cfg.Runtime.TimeScale}
	err = engine.New(cfg, runner).Run(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Printf("simulator failed: %v", err)
		os.Exit(1)
	}
	log.Println("simulator stopped")
}

type deviceExecutor struct {
	timeScale float64
}

func (e *deviceExecutor) Execute(ctx context.Context, gateway simulatorconfig.Gateway, scenario simulatorconfig.Scenario, device simulatorconfig.Device, cycle int) error {
	port := gateway.Ports[device.Protocol]
	address := net.JoinHostPort(gateway.Host, fmt.Sprintf("%d", port))
	dialer := net.Dialer{Timeout: gateway.ConnectTimeout.Duration}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("connect %s: %w", address, err)
	}
	defer conn.Close()

	identity := device.Identity.TerminalID
	switch device.Protocol {
	case "jtt808":
		if err := jtt808Handshake(conn, identity, gateway.AckTimeout.Duration); err != nil {
			return err
		}
	case "teltonika_fmb":
		identity = device.Identity.IMEI
		if err := teltonikaHandshake(conn, identity, gateway.AckTimeout.Duration); err != nil {
			return err
		}
	case "jtt1078":
		return errors.New("jtt1078 scenario execution is reserved for Simulator Task 3")
	default:
		return fmt.Errorf("unsupported protocol %q", device.Protocol)
	}

	log.Printf("scenario=%s device=%s protocol=%s identity=%s cycle=%d connected", scenario.Name, device.Name, device.Protocol, maskIdentity(identity), cycle)
	for index, point := range device.Route {
		if index > 0 {
			if err := wait(ctx, scaled(device.Interval.Duration, e.timeScale)); err != nil {
				return err
			}
		}
		switch device.Protocol {
		case "jtt808":
			if err := sendJTT808Location(conn, identity, point, gateway.AckTimeout.Duration); err != nil {
				return fmt.Errorf("route point %d: %w", index, err)
			}
		case "teltonika_fmb":
			if err := sendTeltonikaAVL(conn, point, gateway.AckTimeout.Duration); err != nil {
				return fmt.Errorf("route point %d: %w", index, err)
			}
		}
		log.Printf("scenario=%s device=%s cycle=%d point=%d lat=%.6f lng=%.6f speed=%.1f", scenario.Name, device.Name, cycle, index+1, point.Latitude, point.Longitude, point.Speed)
	}
	return nil
}

func jtt808Handshake(conn net.Conn, phone string, ackTimeout time.Duration) error {
	registration, err := jtt808.EncodeRegistration(phone)
	if err != nil {
		return fmt.Errorf("encode registration: %w", err)
	}
	if err := writeAll(conn, registration); err != nil {
		return fmt.Errorf("write registration: %w", err)
	}
	if err := readJTT808Ack(conn, ackTimeout); err != nil {
		return fmt.Errorf("registration ack: %w", err)
	}

	auth, err := jtt808.EncodeAuth(phone, "authtoken")
	if err != nil {
		return fmt.Errorf("encode auth: %w", err)
	}
	if err := writeAll(conn, auth); err != nil {
		return fmt.Errorf("write auth: %w", err)
	}
	if err := readJTT808Ack(conn, ackTimeout); err != nil {
		return fmt.Errorf("auth ack: %w", err)
	}
	return nil
}

func sendJTT808Location(conn net.Conn, phone string, point simulatorconfig.Point, ackTimeout time.Duration) error {
	frame, err := jtt808.EncodeLocationReport(phone, point.Latitude, point.Longitude, point.Speed, point.Heading, point.Altitude, time.Now().UTC())
	if err != nil {
		return err
	}
	if err := writeAll(conn, frame); err != nil {
		return err
	}
	return readJTT808Ack(conn, ackTimeout)
}

func readJTT808Ack(conn net.Conn, timeout time.Duration) error {
	if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}
	_, err := jtt808.ReadAckFromConn(conn)
	return err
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
	data = binary.BigEndian.AppendUint64(data, uint64(time.Now().UnixMilli()))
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

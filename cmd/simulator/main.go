package main

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt808"
)

type SimConfig struct {
	Protocol  string          `json:"protocol"`
	Host      string          `json:"host"`
	Port      int             `json:"port"`
	Vehicles  []VehicleConfig `json:"vehicles"`
	Interval  time.Duration   `json:"interval"`
	Count     int             `json:"count"`
	RouteFile string          `json:"route_file"`
	AlarmRate float64         `json:"alarm_rate"`
}

type VehicleConfig struct {
	Phone    string  `json:"phone"`
	IMEI     string  `json:"imei"`
	StartLat float64 `json:"start_lat"`
	StartLng float64 `json:"start_lng"`
	Route    []Point `json:"route"`
}

type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

func main() {
	var (
		protocol   = flag.String("protocol", "jtt808", "protocol: jtt808 or teltonika")
		host       = flag.String("host", "localhost", "gateway host")
		port       = flag.Int("port", 7611, "gateway port")
		phone      = flag.String("phone", "012345678901", "device phone number (JT/T 808) or IMEI (Teltonika)")
		imei       = flag.String("imei", "123456789012345", "device IMEI (Teltonika)")
		interval   = flag.Duration("interval", 5*time.Second, "telemetry report interval")
		count      = flag.Int("count", 0, "number of reports (0 = infinite)")
		vehicles   = flag.Int("vehicles", 1, "number of simulated vehicles")
		lat        = flag.Float64("lat", 39.912345, "start latitude")
		lng        = flag.Float64("lng", 116.407123, "start longitude")
		configFile = flag.String("config", "", "path to JSON config file")
		alarmRate  = flag.Float64("alarm-rate", 0.0, "probability of alarm per report (0-1)")
	)
	flag.Parse()

	cfg := SimConfig{
		Protocol:  *protocol,
		Host:      *host,
		Interval:  *interval,
		Count:     *count,
		AlarmRate: *alarmRate,
	}

	if *configFile != "" {
		data, err := os.ReadFile(*configFile)
		if err != nil {
			log.Fatalf("read config: %v", err)
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			log.Fatalf("parse config: %v", err)
		}
	} else {
		for i := 0; i < *vehicles; i++ {
			vc := VehicleConfig{
				Phone:    fmt.Sprintf("01234567%04d", 8901+i),
				IMEI:     fmt.Sprintf("123456789012%03d", 345+i),
				StartLat: *lat + float64(i)*0.01,
				StartLng: *lng + float64(i)*0.01,
			}
			cfg.Vehicles = append(cfg.Vehicles, vc)
		}
		if *protocol == "jtt808" && *phone != "012345678901" {
			cfg.Vehicles[0].Phone = *phone
		}
		if *protocol == "teltonika" && *imei != "123456789012345" {
			cfg.Vehicles[0].IMEI = *imei
		}
		cfg.Port = *port
	}

	if len(cfg.Vehicles) == 0 {
		log.Fatal("no vehicles configured")
	}

	if cfg.Port == 0 {
		switch cfg.Protocol {
		case "jtt808":
			cfg.Port = 7611
		case "teltonika":
			cfg.Port = 8201
		default:
			log.Fatalf("unknown protocol: %s", cfg.Protocol)
		}
	}

	log.Printf("simulator starting: protocol=%s host=%s:%d vehicles=%d interval=%v",
		cfg.Protocol, cfg.Host, cfg.Port, len(cfg.Vehicles), cfg.Interval)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	var wg sync.WaitGroup
	stop := make(chan struct{})

	for i := range cfg.Vehicles {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			runVehicle(cfg, idx, stop)
		}(i)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-sigCh:
		log.Println("simulator shutting down")
		close(stop)
		<-done
	case <-done:
		log.Println("simulator completed")
	}
	log.Println("simulator stopped")
}

func runVehicle(cfg SimConfig, idx int, stop <-chan struct{}) {
	vc := cfg.Vehicles[idx]
	addr := net.JoinHostPort(cfg.Host, fmt.Sprintf("%d", cfg.Port))

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Printf("vehicle %d connect: %v", idx, err)
		return
	}
	defer conn.Close()

	log.Printf("vehicle %d connected: phone=%s", idx, vc.Phone)

	var deviceID string
	switch cfg.Protocol {
	case "jtt808":
		deviceID = vc.Phone
		if err := jtt808Handshake(conn, vc.Phone); err != nil {
			log.Printf("vehicle %d handshake: %v", idx, err)
			return
		}
	case "teltonika":
		deviceID = vc.IMEI
		if err := teltonikaHandshake(conn, vc.IMEI); err != nil {
			log.Printf("vehicle %d handshake: %v", idx, err)
			return
		}
	default:
		log.Printf("vehicle %d: unknown protocol %s", idx, cfg.Protocol)
		return
	}

	log.Printf("vehicle %d authenticated: %s", idx, deviceID)

	lat := vc.StartLat
	lng := vc.StartLng
	if lat == 0 {
		lat = 39.912345 + float64(idx)*0.01
	}
	if lng == 0 {
		lng = 116.407123 + float64(idx)*0.01
	}

	routeIdx := 0
	reported := 0
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()

	hbTicker := time.NewTicker(30 * time.Second)
	defer hbTicker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-hbTicker.C:
			if cfg.Protocol == "jtt808" {
				hb, err := jtt808.EncodeHeartbeat(vc.Phone)
				if err != nil {
					log.Printf("vehicle %d heartbeat encode: %v", idx, err)
					continue
				}
				if _, err := conn.Write(hb); err != nil {
					log.Printf("vehicle %d heartbeat write: %v", idx, err)
					return
				}
				jtt808.ReadAckFromConn(conn)
			}
		case <-ticker.C:
			if len(vc.Route) > 0 {
				pt := vc.Route[routeIdx%len(vc.Route)]
				lat = pt.Lat
				lng = pt.Lng
				routeIdx++
			} else {
				lat += (rand.Float64() - 0.5) * 0.002
				lng += (rand.Float64() - 0.5) * 0.002
			}
			speed := 20 + rand.Float64()*40
			heading := math.Mod(rand.Float64()*360, 360)
			altitude := 30 + rand.Float64()*50

			var alarmFlag uint32
			if cfg.AlarmRate > 0 && rand.Float64() < cfg.AlarmRate {
				alarmFlag = 0x01
			}

			switch cfg.Protocol {
			case "jtt808":
				if err := sendJTT808Location(conn, vc.Phone, lat, lng, speed, heading, altitude, alarmFlag); err != nil {
					log.Printf("vehicle %d send: %v", idx, err)
					return
				}
			case "teltonika":
				if err := sendTeltonikaAVL(conn, vc.IMEI, lat, lng, speed, heading, altitude); err != nil {
					log.Printf("vehicle %d send: %v", idx, err)
					return
				}
			}

			reported++
			alarmStr := ""
			if alarmFlag != 0 {
				alarmStr = " [SOS ALARM]"
			}
			log.Printf("vehicle %d #%d: lat=%.6f lng=%.6f speed=%.1f%s", idx, reported, lat, lng, speed, alarmStr)

			if cfg.Count > 0 && reported >= cfg.Count {
				log.Printf("vehicle %d done", idx)
				return
			}

			readAck(conn)
		}
	}
}

func jtt808Handshake(conn net.Conn, phone string) error {
	reg, err := jtt808.EncodeRegistration(phone)
	if err != nil {
		return fmt.Errorf("encode registration: %w", err)
	}
	if _, err := conn.Write(reg); err != nil {
		return fmt.Errorf("write registration: %w", err)
	}
	jtt808.ReadAckFromConn(conn)

	auth, err := jtt808.EncodeAuth(phone, "authtoken")
	if err != nil {
		return fmt.Errorf("encode auth: %w", err)
	}
	if _, err := conn.Write(auth); err != nil {
		return fmt.Errorf("write auth: %w", err)
	}
	jtt808.ReadAckFromConn(conn)
	return nil
}

func sendJTT808Location(conn net.Conn, phone string, lat, lng, speed, heading, altitude float64, alarmFlag uint32) error {
	frame, err := jtt808.EncodeLocationReport(phone, lat, lng, speed, heading, altitude, time.Now())
	if err != nil {
		return err
	}
	_, err = conn.Write(frame)
	return err
}

func teltonikaHandshake(conn net.Conn, imei string) error {
	imeiBuf := []byte(imei)
	lenBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBuf, uint16(len(imeiBuf)))
	if _, err := conn.Write(lenBuf); err != nil {
		return fmt.Errorf("write imei length: %w", err)
	}
	if _, err := conn.Write(imeiBuf); err != nil {
		return fmt.Errorf("write imei: %w", err)
	}
	resp := make([]byte, 1)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Read(resp); err != nil {
		return fmt.Errorf("read accept: %w", err)
	}
	if resp[0] != 0x01 {
		return fmt.Errorf("device rejected: 0x%02X", resp[0])
	}
	return nil
}

func sendTeltonikaAVL(conn net.Conn, imei string, lat, lng, speed, heading, altitude float64) error {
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
	data = append(data, 0, 0)
	data = append(data, 0)
	data = append(data, 0, 0)
	data = append(data, 0)
	data = append(data, 0, 0)
	data = append(data, 0)

	data = append(data, recordCount)

	pkt := make([]byte, 0, 4+4+len(data)+4)
	pkt = binary.BigEndian.AppendUint32(pkt, 0)
	pkt = binary.BigEndian.AppendUint32(pkt, uint32(len(data)))
	pkt = append(pkt, data...)
	crc := crc32IEEE(data)
	pkt = binary.BigEndian.AppendUint32(pkt, crc)

	_, err := conn.Write(pkt)
	return err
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

func readAck(conn net.Conn) {
	buf := make([]byte, 1024)
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	conn.Read(buf)
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

var _ = strings.TrimSpace

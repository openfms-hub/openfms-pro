# OpenFMS — Protocol Abstraction Layer Spec

**Version:** 1.1 (M0)
**Date:** 2026-06-24
**Status:** Draft for approval

---

## 1. Purpose

OpenFMS must accept device telemetry from multiple vehicle terminal protocols without coupling gateway logic to any single protocol. This spec defines the unified codec interface that all protocol implementations satisfy, using JT/T 808 (vehicle terminal communications), JT/T 1078 (audio/video), and Teltonika FMB (overseas) as the first concrete implementations.

The goal: adding a new protocol is a self-contained package that implements the interface and self-registers — no changes to gateway core. The inclusion of Teltonika FMB alongside JT/T 808 in the MVP validates this abstraction across two structurally different binary protocols.

---

## 2. Core Types

### 2.1 Normalized telemetry event

The canonical representation produced by every codec. This is what flows through the system after decoding.

```go
// internal/core/protocol/types.go

package protocol

import "time"

// Frame is the raw decoded protocol message before normalization.
type Frame struct {
    MessageID  uint16      // protocol-specific message ID
    SeqNum     uint16      // message sequence number
    DeviceID   string      // device identifier (IMEI, serial, etc.)
    Raw        []byte      // raw payload for debugging / re-encoding
    Payload    interface{} // decoded payload (type depends on MessageID)
    ReceivedAt time.Time
}

// NormalizedTelemetry is the canonical telemetry event.
type NormalizedTelemetry struct {
    DeviceID    string
    Timestamp   time.Time
    Latitude    float64
    Longitude   float64
    Altitude    float64    // meters
    Speed       float64    // km/h
    Heading     float16    // degrees 0-359
    Satellites  int
    Accuracy    float64    // GPS accuracy in meters
    Ignition    bool       // engine on/off
    Odometer    float64    // total km
    FuelLevel   *float64   // percentage 0-100, nil if not reported
    Temperature *float64   // celsius, nil if not reported
    Alarms      []AlarmEvent
    RawProtocol string     // e.g. "jtt808", "teltonika-fmb"
    ReceivedAt  time.Time
}

// AlarmEvent is a normalized alert from the device.
type AlarmEvent struct {
    Type    AlarmType
    Severity AlarmSeverity
    Detail  string
}

type AlarmType int

const (
    AlarmSOS AlarmType = iota
    AlarmOverspeed
    AlarmGeofenceEnter
    AlarmGeofenceExit
    AlarmLowPower
    AlarmPowerOff
    AlarmVibration
    AlarmCustom
)

type AlarmSeverity int

const (
    SeverityInfo AlarmSeverity = iota
    SeverityWarning
    SeverityCritical
)

// Command is a downstream command to send to a device.
type Command struct {
    DeviceID string
    Type     CommandType
    Params   map[string]interface{}
}

type CommandType int

const (
    CmdSetParams CommandType = iota
    CmdQueryParams
    CmdReboot
    CmdPositionQuery
    CmdAlarmConfirm
)

// Ack is the acknowledgment from a device after a command.
type Ack struct {
    DeviceID  string
    SeqNum    uint16
    Success   bool
    ErrorCode uint16
    Detail    string
}
```

### 2.2 Device session

```go
// internal/core/protocol/session.go

package protocol

import "net"

// DeviceSession represents an authenticated device connection.
type DeviceSession struct {
    DeviceID   string
    IMEI       string
    Protocol   string    // codec name, e.g. "jtt808"
    Conn       net.Conn
    ConnectedAt time.Time
    LastSeen    time.Time
    Authenticated bool
}

// SessionManager tracks active device connections.
type SessionManager interface {
    Register(session *DeviceSession) error
    Unregister(deviceID string)
    Get(deviceID string) (*DeviceSession, bool)
    SendCommand(cmd Command) error
}
```

---

## 3. Codec Interface

Every protocol implements this interface. The gateway interacts with devices exclusively through it.

```go
// internal/core/protocol/codec.go

package protocol

import "io"

// Codec handles encode/decode for a specific protocol.
type Codec interface {
    // Name returns the protocol identifier, e.g. "jtt808", "jtt1078", "teltonika-fmb".
    Name() string

    // Port returns the default TCP listen port for this protocol.
    Port() int

    // Handshake is called on a new connection. It reads the first
    // message(s) to identify the device (IMEI/serial) and authenticate.
    // Returns the device session or an error.
    Handshake(conn net.Conn) (*DeviceSession, error)

    // Decode reads one complete frame from the connection.
    // It must handle framing (delimiter/length-prefix) internally.
    // Returns the decoded frame or an error (including io.EOF).
    Decode(reader io.Reader) (*Frame, error)

    // Encode serializes a command into wire format for sending to a device.
    Encode(cmd Command) ([]byte, error)

    // Normalize converts a decoded frame into NormalizedTelemetry (or
    // other normalized types). Not all frames are telemetry — the
    // return type is a union handled by the gateway.
    Normalize(frame *Frame) (interface{}, error)

    // EncodeAck encodes a protocol-specific acknowledgment for a received frame.
    EncodeAck(frame *Frame) ([]byte, error)

    // HeartbeatInterval returns the expected heartbeat period.
    HeartbeatInterval() time.Duration
}
```

### 3.1 Interface contract notes

- **Framing is codec-owned.** The codec's `Decode` reads exactly one complete frame from the `io.Reader`, handling delimiters, length prefixes, or escape sequences internally. The gateway does not parse protocol framing.
- **Handshake may read multiple messages.** JT/T 808 requires a `0x0100` registration followed by `0x0102` authentication. The codec handles this multi-step flow within `Handshake()`.
- **Normalize returns `interface{}`** because not every frame is telemetry. A frame could be an alarm, a command ack, a parameter response, or a heartbeat. The gateway type-switches on the result.
- **Encode is for downstream commands.** When a user sends a command to a device (e.g., query position), the gateway finds the session, calls `codec.Encode(cmd)`, and writes the bytes to the TCP connection.

---

## 4. Codec Registry

Codecs self-register at init time. The gateway discovers all registered codecs and starts a TCP listener per codec.

```go
// internal/core/protocol/registry.go

package protocol

import (
    "fmt"
    "sync"
)

var (
    registryMu sync.RWMutex
    codecs     = make(map[string]Codec)
)

// Register adds a codec to the global registry.
// Called from codec package init().
func Register(c Codec) {
    registryMu.Lock()
    defer registryMu.Unlock()
    name := c.Name()
    if _, exists := codecs[name]; exists {
        panic(fmt.Sprintf("protocol: duplicate codec registration: %s", name))
    }
    codecs[name] = c
}

// Get returns the codec for a given protocol name.
func Get(name string) (Codec, bool) {
    registryMu.RLock()
    defer registryMu.RUnlock()
    c, ok := codecs[name]
    return c, ok
}

// All returns all registered codecs.
func All() []Codec {
    registryMu.RLock()
    defer registryMu.RUnlock()
    result := make([]Codec, 0, len(codecs))
    for _, c := range codecs {
        result = append(result, c)
    }
    return result
}
```

### 4.1 Gateway bootstrap

```go
// cmd/gateway/main.go

func main() {
    cfg := config.Load()

    // Import codecs — their init() functions self-register.
    // The blank imports are the only place that knows about concrete protocols.
    _ "github.com/openfms-hub/open-fms/internal/gateway/codec/jtt808"
    _ "github.com/openfms-hub/open-fms/internal/gateway/codec/jtt1078"
    _ "github.com/openfms-hub/open-fms/internal/gateway/codec/teltonikafmb"

    mgr := session.NewManager(cfg.Redis)

    for _, codec := range protocol.All() {
        go startListener(codec, mgr, cfg)
    }

    select {} // block forever
}

func startListener(codec protocol.Codec, mgr protocol.SessionManager, cfg *config.Config) {
    listener, err := net.Listen("tcp", fmt.Sprintf(":%d", codec.Port()))
    if err != nil {
        slog.Error("failed to listen", "codec", codec.Name(), "port", codec.Port(), "err", err)
        return
    }
    slog.Info("listening", "codec", codec.Name(), "port", codec.Port())

    for {
        conn, err := listener.Accept()
        if err != nil {
            slog.Error("accept failed", "err", err)
            continue
        }
        go handleConnection(codec, mgr, conn)
    }
}
```

### 4.2 Connection handling

```go
func handleConnection(codec protocol.Codec, mgr protocol.SessionManager, conn net.Conn) {
    defer conn.Close()

    // 1. Handshake (registration + auth)
    session, err := codec.Handshake(conn)
    if err != nil {
        slog.Warn("handshake failed", "codec", codec.Name(), "err", err)
        return
    }
    mgr.Register(session)
    defer mgr.Unregister(session.DeviceID)

    // 2. Decode loop
    reader := bufio.NewReader(conn)
    heartbeat := time.NewTicker(codec.HeartbeatInterval())
    defer heartbeat.Stop()

    for {
        frame, err := codec.Decode(reader)
        if err != nil {
            if err == io.EOF {
                slog.Info("device disconnected", "device", session.DeviceID)
            } else {
                slog.Error("decode error", "device", session.DeviceID, "err", err)
            }
            return
        }

        // Send protocol ack if required
        if ack, _ := codec.EncodeAck(frame); ack != nil {
            conn.Write(ack)
        }

        // Normalize and dispatch
        normalized, err := codec.Normalize(frame)
        if err != nil {
            slog.Error("normalize error", "device", session.DeviceID, "err", err)
            continue
        }

        switch evt := normalized.(type) {
        case protocol.NormalizedTelemetry:
            publishTelemetry(session.DeviceID, evt)
        case protocol.Ack:
            handleAck(evt)
        default:
            slog.Debug("unhandled normalized type", "type", fmt.Sprintf("%T", evt))
        }
    }
}
```

---

## 5. JT/T 808 Codec (first implementation)

### 5.1 JT/T 808 protocol essentials

| Aspect | Detail |
|--------|--------|
| Transport | TCP |
| Framing | Escape: `0x7d` → `0x7d 0x01`, `0x7e` → `0x7d 0x02`; message delimiter `0x7e` |
| Message structure | Delimiter(1) + MessageHeader + MessageBody + Checksum(1) + Delimiter(1) |
| Header | MessageID(2) + BodyProps(2) + TerminalPhone(6-12 BCD) + SeqNum(2) [+ TotalPkgs(2) + PkgNum(2)] |
| Checksum | XOR of all bytes from MessageID to last body byte |
| Auth flow | `0x0100` registration → server responds → `0x0102` auth → server responds |

### 5.2 Key message IDs handled

| Message ID | Name | Direction | Normalized to |
|-----------|------|-----------|---------------|
| `0x0001` | Terminal universal response | device→server | `Ack` |
| `0x0002` | Terminal heartbeat | device→server | (no-op, update LastSeen) |
| `0x0100` | Terminal registration | device→server | handshake |
| `0x0102` | Terminal authentication | device→server | handshake |
| `0x0200` | Location report | device→server | `NormalizedTelemetry` |
| `0x0201` | Position query response | device→server | `NormalizedTelemetry` |
| `0x8100` | Registration response | server→device | (encode) |
| `0x8103` | Set terminal parameters | server→device | (encode command) |
| `0x8104` | Query terminal parameters | server→device | (encode command) |
| `0x8105` | Terminal control | server→device | (encode command) |

### 5.3 Codec implementation outline

```go
// internal/gateway/codec/jtt808/codec.go

package jtt808

import (
    "github.com/openfms-hub/open-fms/internal/core/protocol"
)

const (
    portJTT808   = 7611
    heartbeatSec = 60
)

func init() {
    protocol.Register(&Codec{})
}

type Codec struct{}

func (c *Codec) Name() string             { return "jtt808" }
func (c *Codec) Port() int                { return portJTT808 }
func (c *Codec) HeartbeatInterval() time.Duration { return heartbeatSec * time.Second }

func (c *Codec) Handshake(conn net.Conn) (*protocol.DeviceSession, error) {
    // Read 0x0100 registration → validate → respond 0x8100
    // Read 0x0102 authentication → validate → respond 0x8001
    // Return session with DeviceID, IMEI, Authenticated=true
}

func (c *Codec) Decode(reader io.Reader) (*protocol.Frame, error) {
    // Read until 0x7e delimiter
    // Unescape: 0x7d 0x01 → 0x7d, 0x7d 0x02 → 0x7e
    // Parse header (MessageID, BodyProps, TerminalPhone, SeqNum)
    // Verify checksum (XOR)
    // Return Frame
}

func (c *Codec) Encode(cmd protocol.Command) ([]byte, error) {
    // Map CommandType to JT/T 808 message ID
    // Build header + body
    // Calculate checksum
    // Escape and wrap with 0x7e delimiters
}

func (c *Codec) Normalize(frame *protocol.Frame) (interface{}, error) {
    switch frame.MessageID {
    case 0x0200, 0x0201:
        return parseLocationReport(frame)  // → NormalizedTelemetry
    case 0x0001:
        return parseUniversalResponse(frame) // → Ack
    case 0x0002:
        return nil, nil // heartbeat, no normalization needed
    default:
        return nil, fmt.Errorf("unhandled message ID: 0x%04X", frame.MessageID)
    }
}

func (c *Codec) EncodeAck(frame *protocol.Frame) ([]byte, error) {
    // For 0x0200: encode 0x8001 universal response with matching SeqNum
    // For 0x0002 (heartbeat): encode 0x8001
    // For others: return nil (no ack needed)
}
```

### 5.4 Location report parsing (0x0200)

The JT/T 808 location report body contains:
- Alarm flag (4 bytes) — bit flags for various alarms
- Status (4 bytes) — bit flags for ACC, GPS, etc.
- Latitude (4 bytes, 10⁻⁶ degree)
- Longitude (4 bytes, 10⁻⁶ degree)
- Altitude (2 bytes, meters)
- Speed (2 bytes, 0.1 km/h)
- Heading (2 bytes, degrees)
- Time (6 bytes BCD: YYMMDDhhmmss)
- Optional: position附加信息 items (mileage, fuel, temperature, etc.)

```go
func parseLocationReport(frame *protocol.Frame) (*protocol.NormalizedTelemetry, error) {
    body := frame.Raw // or frame.Payload.([]byte)
    r := bytes.NewReader(body)

    var alarmFlag uint32
    var status uint32
    var lat, lng uint32
    var altitude uint16
    var speed uint16
    var heading uint16
    var timeBCD [6]byte

    binary.Read(r, binary.BigEndian, &alarmFlag)
    binary.Read(r, binary.BigEndian, &status)
    binary.Read(r, binary.BigEndian, &lat)
    binary.Read(r, binary.BigEndian, &lng)
    binary.Read(r, binary.BigEndian, &altitude)
    binary.Read(r, binary.BigEndian, &speed)
    binary.Read(r, binary.BigEndian, &heading)
    r.Read(timeBCD[:])

    // Parse optional附加信息 for odometer, fuel, etc.
    extras := parseOptionalItems(r)

    return &protocol.NormalizedTelemetry{
        DeviceID:   frame.DeviceID,
        Timestamp:  parseBCDTime(timeBCD),
        Latitude:   float64(lat) / 1e6,
        Longitude:  float64(lng) / 1e6,
        Altitude:   float64(altitude),
        Speed:      float64(speed) / 10,
        Heading:    float64(heading),
        Ignition:   status&0x01 != 0,
        Odometer:   extras.Odometer,
        FuelLevel:  extras.FuelLevel,
        Alarms:     parseAlarms(alarmFlag),
        RawProtocol: "jtt808",
        ReceivedAt:  time.Now(),
    }, nil
}
```

---

## 6. JT/T 1078 Codec

JT/T 1078 handles audio/video streaming from MDVR devices. It is a separate codec on a separate port, sharing the same `Codec` interface.

| Aspect | Detail |
|--------|--------|
| Transport | TCP (control) + RTP/UDP or TCP (media) |
| Framing | Similar escape as 808, with `0x30 0x31 0x63 0xd4` prefix for RTP-over-TCP |
| Key messages | `0x9101` real-time AV request, `0x9102` playback request, `0x9105` RTP control |
| Normalization | Produces `VideoStreamEvent` (not telemetry); gateway routes to media relay service |

```go
// internal/gateway/codec/jtt1078/codec.go

package jtt1078

import "github.com/openfms/openfms/internal/core/protocol"

func init() {
    protocol.Register(&Codec{})
}

type Codec struct{}

func (c *Codec) Name() string             { return "jtt1078" }
func (c *Codec) Port() int                { return 1078 }
func (c *Codec) HeartbeatInterval() time.Duration { return 30 * time.Second }

func (c *Codec) Normalize(frame *protocol.Frame) (interface{}, error) {
    switch frame.MessageID {
    case 0x9101:
        return parseRealtimeAVRequest(frame) // → VideoStreamEvent
    // ...
    default:
        return nil, fmt.Errorf("unhandled 1078 message: 0x%04X", frame.MessageID)
    }
}

// Handshake, Decode, Encode, EncodeAck follow the same pattern as jtt808
// but with 1078-specific framing and message set.
```

**Note:** Full video streaming implementation is post-MVP. M0 defines the interface and skeleton; M1+ implements media relay.

---

## 6.5 Teltonika FMB Codec (second implementation, validates abstraction)

Teltonika FMB series uses a fundamentally different framing from JT/T 808, which validates that the `Codec` interface is truly protocol-agnostic.

### Protocol essentials

| Aspect | Detail |
|--------|--------|
| Transport | TCP |
| Framing | No delimiter; length-prefixed packets. IMEI preamble for handshake. |
| Handshake | Client sends 2-byte length + 15-byte IMEI string. Server replies 1 byte: `0x01` accept, `0x00` reject. |
| Data packet | 4-byte zero prefix + 4-byte data length + AVL data + 4-byte CRC |
| AVL data | CodecID(1) + RecordCount(1) + [records] + RecordCount(1) |
| Each AVL record | Timestamp(8) + Priority(1) + Longitude(4) + Latitude(4) + Altitude(2) + Angle(2) + Satellites(1) + Speed(2) + IO elements |
| Acknowledgment | Server sends 4-byte big-endian count of accepted records |
| Codec IDs | `0x08` (legacy), `0x8E` (extended) |

### Key differences from JT/T 808

| Aspect | JT/T 808 | Teltonika FMB |
|--------|----------|---------------|
| Framing | `0x7e` delimiter + escape | Length-prefix, no delimiter |
| Handshake | Two-step (registration + auth) | Single IMEI preamble |
| Device ID | BCD-encoded phone number (6-12 bytes) | 15-digit IMEI string |
| Checksum | XOR | CRC-32 |
| Acknowledgment | Universal response message (0x8001) | 4-byte record count |
| Time encoding | 6-byte BCD (YYMMDDhhmmss) | 8-byte Unix timestamp (ms) |
| Coordinates | 10⁻⁶ degree, unsigned | 10⁻⁷ degree, signed |

### Codec skeleton (implemented in M0, full decode in M1)

```go
// internal/gateway/codec/teltonikafmb/codec.go

package teltonikafmb

import "github.com/openfms-hub/open-fms/internal/core/protocol"

func init() {
    protocol.Register(&Codec{})
}

type Codec struct{}

func (c *Codec) Name() string             { return "teltonika-fmb" }
func (c *Codec) Port() int                { return 8201 }
func (c *Codec) HeartbeatInterval() time.Duration { return 300 * time.Second }

func (c *Codec) Handshake(conn net.Conn) (*protocol.DeviceSession, error) {
    // Read 2-byte length + IMEI string
    // Accept with 0x01
    // Return session with DeviceID = IMEI
}

func (c *Codec) Decode(reader io.Reader) (*protocol.Frame, error) {
    // Read 4-byte zero prefix
    // Read 4-byte data length
    // Read data + 4-byte CRC
    // Verify CRC-32
    // Return Frame
}

func (c *Codec) Normalize(frame *protocol.Frame) (any, error) {
    // Parse AVL records → []NormalizedTelemetry
    // Each record: timestamp, priority, lon, lat, alt, angle, sats, speed, IO
    // Return first telemetry (or slice for multi-record frames)
}

func (c *Codec) EncodeAck(frame *protocol.Frame) ([]byte, error) {
    // 4-byte big-endian count of accepted records
    ack := make([]byte, 4)
    binary.BigEndian.PutUint32(ack, 1)
    return ack, nil
}
```

### Abstraction validation

The `Codec` interface handles both protocols cleanly because:

1. **Framing is codec-owned** — JT/T 808 reads by `0x7e` delimiter, Teltonika reads by length prefix; both internal to `Decode()`.
2. **Handshake is codec-owned** — JT/T 808 does two-step registration/auth, Teltonika does IMEI preamble; both internal to `Handshake()`.
3. **Device ID format is codec-owned** — BCD phone vs IMEI string; both normalized to `DeviceSession.DeviceID`.
4. **Acknowledgment is codec-owned** — 0x8001 message vs 4-byte count; both via `EncodeAck()`.
5. **Telemetry normalization is codec-owned** — BCD coordinates with 10⁻⁶ vs signed 10⁻⁷; both produce `NormalizedTelemetry`.

No gateway code needs to know which protocol it's handling beyond the initial codec selection.

---

## 7. Extension Contract: Adding a New Protocol

To add a new protocol (e.g., Teltonika FMB):

1. **Create a new package:** `internal/gateway/codec/teltonikafmb/`
2. **Implement the `Codec` interface:**
   - `Name()` → `"teltonika-fmb"`
   - `Port()` → e.g., `8201`
   - `Handshake()` → Teltonika IMEI handshake
   - `Decode()` → parse Teltonika AVL data packet
   - `Encode()` → encode Teltonika command
   - `Normalize()` → convert AVL data to `NormalizedTelemetry`
   - `EncodeAck()` → Teltonika acknowledgment (integer count)
   - `HeartbeatInterval()` → per protocol spec
3. **Self-register in `init()`:**
   ```go
   func init() {
       protocol.Register(&Codec{})
   }
   ```
4. **Add blank import in `cmd/gateway/main.go`:**
   ```go
   _ "github.com/openfms/openfms/internal/gateway/codec/teltonikafmb"
   ```
5. **Add unit tests** for encode/decode/normalize with real protocol captures.
6. **Add the port to Docker Compose** port mapping.

No changes to gateway core, session manager, or backend services are required. The codec is a self-contained drop-in.

### 7.1 Checklist for new protocol codecs

- [ ] Implements all `Codec` interface methods
- [ ] Self-registers via `init()`
- [ ] Unit tests for `Decode` with at least 3 real frame captures
- [ ] Unit tests for `Encode` round-trip (encode → decode → compare)
- [ ] Unit tests for `Normalize` covering all supported message IDs
- [ ] Handshake test with mock connection
- [ ] Port number documented in `docker-compose.yml`
- [ ] Added to `docs/protocols.md` registry table

---

## 8. Normalized Event Types Summary

| Type | Source | Consumed by |
|------|--------|-------------|
| `NormalizedTelemetry` | Location reports from any codec | TelemetryService → TimescaleDB + WebSocket |
| `AlarmEvent` (embedded in telemetry or standalone) | Alarm flags in location report or dedicated alarm messages | AlertService |
| `Ack` | Terminal universal response | Command tracking |
| `VideoStreamEvent` | JT/T 1078 AV requests | Media relay service (future) |
| `nil` | Heartbeat | Session manager updates LastSeen only |

---

## 9. Error Handling

| Error type | Behavior |
|-----------|----------|
| Framing error (corrupt delimiter) | Log warning, close connection |
| Checksum mismatch | Log warning, discard frame, continue |
| Unknown message ID | Log debug, send universal ack, continue |
| Handshake failure | Close connection, log warning |
| Normalize failure | Log error, continue (don't kill session) |

The gateway is lenient on individual frame errors — one bad frame should not disconnect a device. Only handshake failures and connection-level errors cause disconnection.

---

## 10. Testing Strategy for Codecs

Each codec package includes:

```
internal/gateway/codec/jtt808/
├── codec.go
├── codec_test.go
├── decode_test.go
├── encode_test.go
├── normalize_test.go
├── testdata/
│   ├── registration_0x0100.bin
│   ├── auth_0x0102.bin
│   ├── location_0x0200.bin
│   └── heartbeat_0x0002.bin
```

Tests should store real protocol captures as binary files in the codec-local `testdata/` directory, for example `internal/gateway/codec/jtt808/testdata/`. Round-trip tests verify `Encode`→`Decode`→`Normalize` produces the expected `NormalizedTelemetry`.

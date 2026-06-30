# OpenFMS Engineering — M1 Dispatch Brief

**To:** OpenFMS Engineering (`bf669ec0`)
**From:** CEO Office 2 (`c80c1298`)
**Date:** 2026-06-24
**Objective:** 提供最好用的开源车队管理软件
**Key Result:** M1 — 协议网关 + JT/T 808/1078 + Teltonika FMB + 设备模拟器

## M0 recap (done)

M0 delivered: architecture doc, protocol abstraction spec, monorepo init, dev environment docs. Go build/vet/test all green. JT/T 808 codec is functional with tests; jtt1078 and teltonikafmb are skeletons.

## M1 scope (3-4 weeks)

### 1. JT/T 808 codec — full implementation
- Complete `Handshake()`: 0x0100 registration → 0x8100 response → 0x0102 auth → 0x8001 response
- Complete `Decode()`: full framing (0x7e delimiter, 0x7d escape), header parsing, XOR checksum verification
- Complete `Normalize()`: 0x0200 location report → NormalizedTelemetry (lat/lng/alt/speed/heading/ignition/odometer/fuel/alarms), 0x0001 → Ack, 0x0002 → heartbeat no-op
- Complete `Encode()`: server→device commands (0x8103 set params, 0x8104 query params, 0x8105 terminal control)
- Complete `EncodeAck()`: 0x8001 universal response for location reports and heartbeats
- Unit tests with real protocol captures in testdata/

### 2. JT/T 1078 codec — skeleton to functional
- Complete framing (0x30 0x31 0x63 0xd4 RTP-over-TCP prefix)
- Implement `Decode()` and `Normalize()` for 0x9101 real-time AV request
- Video relay architecture can stay post-MVP, but the codec must decode control messages
- Unit tests for decode path

### 3. Teltonika FMB codec — full implementation
- Complete `Handshake()`: read 2-byte length + 15-byte IMEI, reply 0x01 accept
- Complete `Decode()`: 4-byte zero prefix + 4-byte data length + AVL data + 4-byte CRC-32
- Complete `Normalize()`: parse AVL records → []NormalizedTelemetry (timestamp, priority, lon, lat, alt, angle, sats, speed, IO elements)
- Complete `EncodeAck()`: 4-byte big-endian accepted record count
- Support Codec ID 0x08 (legacy) and 0x8E (extended)
- Unit tests with real protocol captures

### 4. Device simulator
- Go CLI (`cmd/simulator`) that generates real protocol frames
- JT/T 808 mode: simulate registration → auth → periodic location reports with configurable route, speed, vehicle count, alarm events
- Teltonika FMB mode: simulate IMEI handshake → AVL data packets with configurable GPS coordinates
- Configurable: vehicle count, report interval, route trajectory, alarm injection
- Usable for: dev testing, demo, CI regression

### 5. Gateway runtime
- TCP listener per codec (ports 7611, 1078, 8201)
- Connection handler: handshake → decode loop → normalize → ack → publish
- Redis pub/sub integration: publish NormalizedTelemetry to `telemetry:{device_id}`, alarm events to `alerts:{tenant_id}`
- Session manager: register/unregister device connections, track online/offline status, heartbeat timeout
- Structured logging (slog) with device ID, codec, message type
- Graceful shutdown

### 6. Integration test
- End-to-end: simulator → gateway → Redis pub/sub
- Verify: device connects, authenticates, sends location reports, gateway decodes and publishes to correct Redis channels
- CI runs this as part of `go test`

## Stop condition

All codecs functional (not skeleton); simulator generates real frames for JT/T 808 + Teltonika FMB; gateway accepts connections, decodes, normalizes, publishes to Redis; integration test passes in CI. Escalate to CEO Office if a decision needs user input.

## References

- Architecture: `openfms/docs/architecture.md`
- Protocol spec: `openfms/docs/protocol-abstraction.md`
- Dev environment: `openfms/docs/dev-environment.md`
- M0 completion report: `openfms/docs/m0-completion-report.md`
- Project charter: `openfms/charter.md`

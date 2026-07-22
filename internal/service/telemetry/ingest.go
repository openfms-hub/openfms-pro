package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/ingestiondiag"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/service/repository"
	goredis "github.com/redis/go-redis/v9"
)

type pubSubClient interface {
	PSubscribeVerified(ctx context.Context, patterns ...string) (*goredis.PubSub, error)
}

type deviceResolver interface {
	GetByDeviceID(ctx context.Context, deviceID string) (*repository.Device, error)
}

type IngestService struct {
	repo        repository.TelemetryRepository
	devices     deviceResolver
	diagnostics diagnosticRecorder
	rdb         pubSubClient
	logger      *slog.Logger
}

func NewIngestService(repo repository.TelemetryRepository, rdb pubSubClient, logger *slog.Logger) *IngestService {
	return NewIngestServiceWithDevices(repo, nil, rdb, logger)
}

func NewIngestServiceWithDevices(repo repository.TelemetryRepository, devices deviceResolver, rdb pubSubClient, logger *slog.Logger) *IngestService {
	return NewIngestServiceWithDiagnostics(repo, devices, nil, rdb, logger)
}

func NewIngestServiceWithDiagnostics(repo repository.TelemetryRepository, devices deviceResolver, diagnostics diagnosticRecorder, rdb pubSubClient, logger *slog.Logger) *IngestService {
	if logger == nil {
		logger = slog.Default()
	}
	return &IngestService{
		repo:        repo,
		devices:     devices,
		diagnostics: diagnostics,
		rdb:         rdb,
		logger:      logger,
	}
}

func (s *IngestService) Run(ctx context.Context) error {
	pubsub, err := s.rdb.PSubscribeVerified(ctx, "telemetry:*")
	if err != nil {
		return err
	}
	defer pubsub.Close()

	msgCh := pubsub.Channel(goredis.WithChannelSize(256))
	s.logger.Info("telemetry ingest started, subscribed to telemetry:*")

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("telemetry ingest stopped")
			return ctx.Err()
		case msg, ok := <-msgCh:
			if !ok {
				s.logger.Info("telemetry ingest redis channel closed")
				return nil
			}
			s.handleMessage(ctx, msg.Channel, []byte(msg.Payload))
		}
	}
}

func (s *IngestService) handleMessage(ctx context.Context, channel string, payload []byte) {
	deviceID := strings.TrimPrefix(channel, "telemetry:")
	if deviceID == channel || deviceID == "" {
		return
	}

	var tel protocol.NormalizedTelemetry
	if err := json.Unmarshal(payload, &tel); err != nil {
		s.logger.Error("failed to unmarshal telemetry", "channel", channel, "err", err)
		return
	}
	if tel.DeviceID == "" {
		tel.DeviceID = deviceID
	}
	if tel.ObservedDeviceID == "" {
		tel.ObservedDeviceID = deviceID
	}
	if tel.Protocol == "" {
		tel.Protocol = "jtt808"
	}
	s.normalizeDeviceID(ctx, &tel)

	if err := s.repo.Insert(ctx, &tel); err != nil {
		s.recordDiagnostic(ctx, ingestiondiag.Event{
			Event:            ingestiondiag.EventError,
			Protocol:         tel.Protocol,
			ProtocolDeviceID: tel.ObservedDeviceID,
			OccurredAt:       time.Now().UTC(),
			ErrorStage:       "telemetry_persist",
			ErrorSummary:     err.Error(),
		})
		s.logger.Error("failed to persist telemetry", "device", tel.DeviceID, "err", err)
		return
	}
	s.recordDiagnostic(ctx, ingestiondiag.Event{
		Event:            ingestiondiag.EventTelemetryWritten,
		Protocol:         tel.Protocol,
		ProtocolDeviceID: tel.ObservedDeviceID,
		OccurredAt:       time.Now().UTC(),
	})
}

func (s *IngestService) recordDiagnostic(ctx context.Context, event ingestiondiag.Event) {
	if s.diagnostics == nil {
		return
	}
	if err := s.diagnostics.RecordEvent(ctx, event); err != nil {
		s.logger.Error("failed to record telemetry diagnostic", "event", event.Event, "device", event.ProtocolDeviceID, "err", err)
	}
}

func (s *IngestService) normalizeDeviceID(ctx context.Context, tel *protocol.NormalizedTelemetry) {
	if s.devices == nil || tel.DeviceID == "" {
		return
	}
	dev, err := s.devices.GetByDeviceID(ctx, tel.DeviceID)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			s.logger.Warn("failed to resolve telemetry device id", "device", tel.DeviceID, "err", err)
		}
		return
	}
	if dev.IMEI == "" || dev.IMEI == tel.DeviceID {
		return
	}
	s.logger.Debug("normalized telemetry device id", "from", tel.DeviceID, "to", dev.IMEI)
	tel.DeviceID = dev.IMEI
}

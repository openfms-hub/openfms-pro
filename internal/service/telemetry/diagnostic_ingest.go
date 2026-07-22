package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/openfms-hub/open-fms/internal/core/ingestiondiag"
	"github.com/openfms-hub/open-fms/internal/service/repository"
	goredis "github.com/redis/go-redis/v9"
)

type diagnosticRecorder interface {
	RecordEvent(context.Context, ingestiondiag.Event) error
}

type DiagnosticIngestService struct {
	recorder diagnosticRecorder
	rdb      pubSubClient
	logger   *slog.Logger
}

func NewDiagnosticIngestService(recorder diagnosticRecorder, rdb pubSubClient, logger *slog.Logger) *DiagnosticIngestService {
	if logger == nil {
		logger = slog.Default()
	}
	return &DiagnosticIngestService{recorder: recorder, rdb: rdb, logger: logger}
}

func (s *DiagnosticIngestService) Run(ctx context.Context) error {
	pubsub, err := s.rdb.PSubscribeVerified(ctx, ingestiondiag.Channel)
	if err != nil {
		return err
	}
	defer pubsub.Close()

	msgCh := pubsub.Channel(goredis.WithChannelSize(256))
	s.logger.Info("ingestion diagnostic service started", "channel", ingestiondiag.Channel)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-msgCh:
			if !ok {
				return nil
			}
			s.handleDiagnosticMessage(ctx, []byte(msg.Payload))
		}
	}
}

func (s *DiagnosticIngestService) handleDiagnosticMessage(ctx context.Context, payload []byte) {
	var event ingestiondiag.Event
	if err := json.Unmarshal(payload, &event); err != nil {
		s.logger.Error("failed to unmarshal ingestion diagnostic", "err", err)
		return
	}
	if s.recorder == nil {
		return
	}
	if err := s.recorder.RecordEvent(ctx, event); err != nil {
		if errors.Is(err, repository.ErrInvalidArgument) {
			s.logger.Warn("invalid ingestion diagnostic", "event", event.Event)
			return
		}
		s.logger.Error("failed to persist ingestion diagnostic", "event", event.Event, "protocol", event.Protocol, "err", err)
	}
}

package device

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/openfms-hub/open-fms/internal/service/repository"
	goredis "github.com/redis/go-redis/v9"
)

type pubSubClient interface {
	PSubscribeVerified(ctx context.Context, patterns ...string) (*goredis.PubSub, error)
}

type StatusRepository interface {
	UpdateStatusByDeviceID(ctx context.Context, deviceID string, status string) error
}

type StatusService struct {
	repo   StatusRepository
	rdb    pubSubClient
	logger *slog.Logger
}

func NewStatusService(repo StatusRepository, rdb pubSubClient, logger *slog.Logger) *StatusService {
	if logger == nil {
		logger = slog.Default()
	}
	return &StatusService{
		repo:   repo,
		rdb:    rdb,
		logger: logger,
	}
}

type statusMessage struct {
	DeviceID string `json:"device_id"`
	Online   bool   `json:"online"`
}

func (s *StatusService) Run(ctx context.Context) error {
	pubsub, err := s.rdb.PSubscribeVerified(ctx, "device:status")
	if err != nil {
		return err
	}
	defer pubsub.Close()

	msgCh := pubsub.Channel(goredis.WithChannelSize(128))
	s.logger.Info("device status service started, subscribed to device:status")

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("device status service stopped")
			return ctx.Err()
		case msg, ok := <-msgCh:
			if !ok {
				s.logger.Info("device status redis channel closed")
				return nil
			}
			s.handleMessage(ctx, []byte(msg.Payload))
		}
	}
}

func (s *StatusService) handleMessage(ctx context.Context, payload []byte) {
	var status statusMessage
	if err := json.Unmarshal(payload, &status); err != nil {
		s.logger.Error("failed to unmarshal device status", "err", err)
		return
	}
	if status.DeviceID == "" {
		return
	}

	next := "offline"
	if status.Online {
		next = "online"
	}

	if err := s.repo.UpdateStatusByDeviceID(ctx, status.DeviceID, next); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.logger.Warn("device status ignored for unknown device", "device", status.DeviceID, "status", next)
			return
		}
		s.logger.Error("failed to update device status", "device", status.DeviceID, "status", next, "err", err)
	}
}

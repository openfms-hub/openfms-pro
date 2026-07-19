package command

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/core/commandbus"
	"github.com/openfms-hub/open-fms/internal/service/repository"
	goredis "github.com/redis/go-redis/v9"
)

type responseSubscriber interface {
	PSubscribeVerified(ctx context.Context, patterns ...string) (*goredis.PubSub, error)
}

type ResponseWorker struct {
	repos *repository.Repositories
	rdb   responseSubscriber
	log   *slog.Logger
}

func NewResponseWorker(repos *repository.Repositories, rdb responseSubscriber, log *slog.Logger) *ResponseWorker {
	if log == nil {
		log = slog.Default()
	}
	return &ResponseWorker{repos: repos, rdb: rdb, log: log}
}

func (w *ResponseWorker) Run(ctx context.Context) error {
	pubsub, err := w.rdb.PSubscribeVerified(ctx, commandbus.ResponseChannel)
	if err != nil {
		return err
	}
	defer pubsub.Close()

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-ch:
			if !ok {
				return nil
			}
			w.handle(ctx, msg.Payload)
		}
	}
}

func (w *ResponseWorker) handle(ctx context.Context, raw string) {
	msg, err := commandbus.UnmarshalResponse(raw)
	if err != nil {
		w.log.Warn("invalid command response message", "err", err)
		return
	}
	tenantID, err := uuid.Parse(msg.TenantID)
	if err != nil {
		w.log.Warn("invalid command response tenant id", "tenant_id", msg.TenantID)
		return
	}
	commandID, err := uuid.Parse(msg.CommandID)
	if err != nil {
		w.log.Warn("invalid command response command id", "command_id", msg.CommandID)
		return
	}
	var attemptID *uuid.UUID
	if msg.AttemptID != "" {
		parsed, err := uuid.Parse(msg.AttemptID)
		if err != nil {
			w.log.Warn("invalid command response attempt id", "attempt_id", msg.AttemptID)
			return
		}
		attemptID = &parsed
	}
	status := msg.Status
	if status == "" {
		if msg.Success {
			status = "succeeded"
		} else {
			status = "failed"
		}
	}
	payload := msg.Payload
	if payload == nil {
		payload = map[string]any{}
	}
	payload["gateway_protocol"] = msg.Protocol
	payload["protocol_command"] = msg.ProtocolCommand
	payload["correlation_id"] = msg.CorrelationID
	if _, err := w.repos.Commands.RecordResponse(ctx, repository.CommandResponseInput{
		TenantID:        tenantID,
		CommandID:       commandID,
		AttemptID:       attemptID,
		ResponseType:    "gateway_dispatch",
		Status:          status,
		Success:         msg.Success,
		ResponsePayload: payload,
		FailureReason:   msg.ErrorMessage,
	}); err != nil {
		w.log.Error("record command gateway response failed", "command_id", msg.CommandID, "err", err)
		return
	}
	result := map[string]any{
		"gateway_dispatch": status,
		"protocol":         msg.Protocol,
		"protocol_command": msg.ProtocolCommand,
	}
	if err := w.repos.Commands.MarkStatus(ctx, tenantID, commandID, status, result, msg.ErrorMessage); err != nil {
		w.log.Error("mark command gateway response status failed", "command_id", msg.CommandID, "status", status, "err", err)
		return
	}
	w.log.Info("command response applied", "command_id", msg.CommandID, "status", status, "success", msg.Success)
}

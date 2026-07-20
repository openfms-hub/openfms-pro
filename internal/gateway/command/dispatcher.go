package command

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/commandbus"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/server"
	goredis "github.com/redis/go-redis/v9"
)

type redisClient interface {
	PSubscribeVerified(ctx context.Context, patterns ...string) (*goredis.PubSub, error)
	PublishCommandResponse(ctx context.Context, msg commandbus.ResponseMessage) error
}

type Dispatcher struct {
	servers map[string]*server.Server
	rdb     redisClient
	log     *slog.Logger
}

func NewDispatcher(servers []*server.Server, rdb redisClient, log *slog.Logger) *Dispatcher {
	if log == nil {
		log = slog.Default()
	}
	index := make(map[string]*server.Server, len(servers))
	for _, srv := range servers {
		if srv != nil && srv.Codec != nil {
			index[srv.Codec.Name()] = srv
		}
	}
	return &Dispatcher{servers: index, rdb: rdb, log: log}
}

func (d *Dispatcher) Run(ctx context.Context) error {
	pubsub, err := d.rdb.PSubscribeVerified(ctx, commandbus.DispatchChannel)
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
			d.handle(ctx, msg.Payload)
		}
	}
}

func (d *Dispatcher) handle(ctx context.Context, raw string) {
	msg, err := commandbus.UnmarshalDispatch(raw)
	if err != nil {
		d.log.Warn("invalid command dispatch message", "event", "command_dispatch_invalid", "err", err)
		return
	}
	d.log.Info("gateway command dispatch received",
		"event", "command_dispatch_received",
		"command_id", msg.CommandID,
		"command_type", msg.CommandType,
		"protocol", msg.Protocol,
		"device_id", msg.DeviceID,
		"protocol_device_id", msg.ProtocolDeviceID)

	status := "succeeded"
	success := true
	errMsg := ""
	if err := d.send(ctx, msg); err != nil {
		status = "failed"
		success = false
		errMsg = err.Error()
		d.log.Warn("gateway command dispatch failed",
			"event", "command_dispatch_failed",
			"command_id", msg.CommandID,
			"command_type", msg.CommandType,
			"protocol", msg.Protocol,
			"device_id", msg.DeviceID,
			"protocol_device_id", msg.ProtocolDeviceID,
			"err", err)
	} else {
		d.log.Info("gateway command dispatched",
			"event", "command_dispatched",
			"command_id", msg.CommandID,
			"command_type", msg.CommandType,
			"protocol", msg.Protocol,
			"device_id", msg.DeviceID,
			"protocol_device_id", msg.ProtocolDeviceID)
	}

	response := commandbus.ResponseMessage{
		TenantID:        msg.TenantID,
		CommandID:       msg.CommandID,
		AttemptID:       msg.AttemptID,
		AssetID:         msg.AssetID,
		DeviceID:        msg.DeviceID,
		Protocol:        msg.Protocol,
		CommandType:     msg.CommandType,
		ProtocolCommand: msg.ProtocolCommand,
		CorrelationID:   msg.CorrelationID,
		Status:          status,
		Success:         success,
		ErrorMessage:    errMsg,
		Payload: map[string]any{
			"gateway":            "openfms-gateway",
			"protocol_device_id": msg.ProtocolDeviceID,
			"sent_at":            time.Now().UTC().Format(time.RFC3339),
		},
		OccurredAt: time.Now().UTC(),
	}
	if err := d.rdb.PublishCommandResponse(ctx, response); err != nil {
		d.log.Error("publish command response failed", "event", "command_response_publish_failed", "command_id", msg.CommandID, "err", err)
	}
}

func (d *Dispatcher) send(ctx context.Context, msg commandbus.DispatchMessage) error {
	srv, ok := d.servers[msg.Protocol]
	if !ok {
		return fmt.Errorf("unsupported gateway protocol: %s", msg.Protocol)
	}
	cmdType, err := toProtocolCommandType(msg.CommandType)
	if err != nil {
		return err
	}
	if msg.ProtocolDeviceID == "" {
		return fmt.Errorf("protocol device id is required")
	}
	cmd := protocol.Command{
		DeviceID: msg.ProtocolDeviceID,
		Type:     cmdType,
		Params:   msg.Params,
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		err := srv.SendCommand(cmd)
		if err == nil {
			return nil
		}
		if !strings.Contains(err.Error(), "device not connected") || time.Now().After(deadline) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func toProtocolCommandType(commandType string) (protocol.CommandType, error) {
	switch commandType {
	case "request_location_once":
		return protocol.CmdPositionQuery, nil
	case "set_position_report_interval":
		return protocol.CmdSetParams, nil
	case "start_live_video":
		return protocol.CmdStartLiveVideo, nil
	case "stop_live_video":
		return protocol.CmdStopLiveVideo, nil
	default:
		return 0, fmt.Errorf("unsupported command type: %s", commandType)
	}
}

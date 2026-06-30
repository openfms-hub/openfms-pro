package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/openfms-hub/open-fms/internal/infra/redis"
	goredis "github.com/redis/go-redis/v9"
)

type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	rdb        *redis.Client
	logger     *slog.Logger

	mu sync.RWMutex
}

func NewHub(rdb *redis.Client) *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		rdb:        rdb,
		logger:     slog.Default(),
	}
}

func (h *Hub) Run(ctx context.Context) {
	go h.subscribeRedis(ctx)

	for {
		select {
		case <-ctx.Done():
			h.logger.Info("websocket hub stopped")
			h.mu.Lock()
			for client := range h.clients {
				close(client.send)
				client.conn.Close()
			}
			h.clients = make(map[*Client]bool)
			h.mu.Unlock()
			return
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			h.logger.Info("client connected", "user", client.userID, "tenant", client.tenantID, "total", len(h.clients))
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
			h.logger.Info("client disconnected", "user", client.userID, "tenant", client.tenantID, "total", len(h.clients))
		}
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) subscribeRedis(ctx context.Context) {
	pubsub := h.rdb.PSubscribe(ctx, "telemetry:*", "alerts:*", "device:status")
	defer pubsub.Close()

	msgCh := pubsub.Channel(goredis.WithChannelSize(256))

	h.logger.Info("hub subscribed to redis pubsub patterns")

	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-msgCh:
			if !ok {
				h.logger.Info("redis pubsub channel closed")
				return
			}
			h.handleRedisMessage(msg.Channel, []byte(msg.Payload))
		}
	}
}

func (h *Hub) handleRedisMessage(channel string, payload []byte) {
	switch {
	case strings.HasPrefix(channel, "telemetry:"):
		deviceID := strings.TrimPrefix(channel, "telemetry:")
		h.dispatchTelemetry(deviceID, payload)

	case strings.HasPrefix(channel, "alerts:"):
		tenantID := strings.TrimPrefix(channel, "alerts:")
		h.dispatchAlert(tenantID, payload)

	case channel == "device:status":
		h.dispatchDeviceStatus(payload)
	}
}

func (h *Hub) dispatchTelemetry(deviceID string, payload []byte) {
	msg := envelope{
		Type:     "location",
		DeviceID: deviceID,
		Data:     json.RawMessage(payload),
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		if !client.subscribed(deviceID) {
			continue
		}
		select {
		case client.send <- data:
		default:
			go h.Unregister(client)
		}
	}
}

func (h *Hub) dispatchAlert(tenantID string, payload []byte) {
	msg := envelope{
		Type: "alert",
		Data: json.RawMessage(payload),
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		if client.tenantID != tenantID {
			continue
		}
		select {
		case client.send <- data:
		default:
			go h.Unregister(client)
		}
	}
}

func (h *Hub) dispatchDeviceStatus(payload []byte) {
	var status struct {
		DeviceID string `json:"device_id"`
		Online   bool   `json:"online"`
	}
	if err := json.Unmarshal(payload, &status); err != nil {
		return
	}

	msg := envelope{
		Type:     "status",
		DeviceID: status.DeviceID,
		Data:     json.RawMessage(payload),
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		if !client.subscribed(status.DeviceID) {
			continue
		}
		select {
		case client.send <- data:
		default:
			go h.Unregister(client)
		}
	}
}

type envelope struct {
	Type     string          `json:"type"`
	DeviceID string          `json:"device_id,omitempty"`
	Data     json.RawMessage `json:"data"`
}

func (e envelope) String() string {
	return fmt.Sprintf("envelope{type=%s device=%s}", e.Type, e.DeviceID)
}

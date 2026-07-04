package ws

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	goredis "github.com/redis/go-redis/v9"
)

type pubSubClient interface {
	PSubscribeVerified(ctx context.Context, patterns ...string) (*goredis.PubSub, error)
}

type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	done       chan struct{}
	rdb        pubSubClient
	logger     *slog.Logger

	mu sync.RWMutex
}

func NewHub(rdb pubSubClient) *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client, 128),
		unregister: make(chan *Client, 128),
		done:       make(chan struct{}),
		rdb:        rdb,
		logger:     slog.Default(),
	}
}

func (h *Hub) Run(ctx context.Context) error {
	var msgCh <-chan *goredis.Message
	var pubsub *goredis.PubSub
	defer close(h.done)

	if h.rdb != nil {
		var err error
		pubsub, err = h.rdb.PSubscribeVerified(ctx, "telemetry:*", "alerts:*", "device:status")
		if err != nil {
			return err
		}
		defer pubsub.Close()
		msgCh = pubsub.Channel(goredis.WithChannelSize(256))
		h.logger.Info("hub subscribed to redis pubsub patterns")
	}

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
			return ctx.Err()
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
		case msg, ok := <-msgCh:
			if !ok {
				if errors.Is(ctx.Err(), context.Canceled) {
					return ctx.Err()
				}
				return fmt.Errorf("websocket hub redis pubsub channel closed")
			}
			h.handleRedisMessage(msg.Channel, []byte(msg.Payload))
		}
	}
}

func (h *Hub) Register(client *Client) {
	select {
	case h.register <- client:
	case <-h.done:
		client.conn.Close()
	}
}

func (h *Hub) Unregister(client *Client) {
	select {
	case h.unregister <- client:
	case <-h.done:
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

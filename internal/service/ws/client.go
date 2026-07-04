package ws

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 30 * time.Second
	maxMessageSize = 4096
	sendBufferSize = 256
)

type Client struct {
	conn          *websocket.Conn
	userID        string
	tenantID      string
	subscriptions map[string]bool
	subscribeAll  bool
	send          chan []byte
	hub           *Hub

	mu sync.RWMutex
}

func newClient(conn *websocket.Conn, userID, tenantID string, hub *Hub) *Client {
	return &Client{
		conn:          conn,
		userID:        userID,
		tenantID:      tenantID,
		subscriptions: make(map[string]bool),
		send:          make(chan []byte, sendBufferSize),
		hub:           hub,
	}
}

func (c *Client) subscribed(deviceID string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.subscribeAll || c.subscriptions[deviceID]
}

func (c *Client) addSubscription(deviceID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.subscriptions[deviceID] = true
}

func (c *Client) removeSubscription(deviceID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.subscriptions, deviceID)
}

func (c *Client) setSubscribeAll(enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.subscribeAll = enabled
}

type clientCommand struct {
	Action   string `json:"action"`
	DeviceID string `json:"device_id"`
}

func (c *Client) readPump() {
	defer func() {
		c.hub.Unregister(c)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				slog.Warn("websocket read error", "user", c.userID, "err", err)
			}
			return
		}

		var cmd clientCommand
		if err := json.Unmarshal(message, &cmd); err != nil {
			continue
		}

		switch cmd.Action {
		case "subscribe":
			if cmd.DeviceID != "" {
				c.addSubscription(cmd.DeviceID)
			}
		case "subscribe_all":
			c.setSubscribeAll(true)
		case "unsubscribe":
			if cmd.DeviceID != "" {
				c.removeSubscription(cmd.DeviceID)
			}
		case "unsubscribe_all":
			c.setSubscribeAll(false)
		case "ping":
			pong, _ := json.Marshal(clientCommand{Action: "pong"})
			select {
			case c.send <- pong:
			default:
			}
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

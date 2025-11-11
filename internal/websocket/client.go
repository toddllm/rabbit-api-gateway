package websocket

import (
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period (must be less than pongWait)
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 8192
)

// Client represents a single WebSocket connection
type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte
	playerID string
	logger   *zap.SugaredLogger
}

// ClientMessage represents a message from a client
type ClientMessage struct {
	Type    string                 `json:"type"`
	Payload map[string]interface{} `json:"payload"`
}

// NewClient creates a new WebSocket client
func NewClient(hub *Hub, conn *websocket.Conn, playerID string, logger *zap.SugaredLogger) *Client {
	return &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan []byte, 256),
		playerID: playerID,
		logger:   logger,
	}
}

// readPump pumps messages from the WebSocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.logger.Errorf("WebSocket error: %v", err)
			}
			break
		}

		// Parse client message
		var msg ClientMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			c.logger.Errorf("Failed to parse client message: %v", err)
			continue
		}

		// Handle different message types
		c.handleClientMessage(&msg)
	}
}

// writePump pumps messages from the hub to the WebSocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// The hub closed the channel
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to the current websocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleClientMessage handles messages received from the client
func (c *Client) handleClientMessage(msg *ClientMessage) {
	switch msg.Type {
	case "ping":
		// Respond with pong
		response := map[string]interface{}{
			"type":      "pong",
			"timestamp": time.Now().UnixMilli(),
		}
		data, _ := json.Marshal(response)
		c.send <- data

	case "player_action":
		// Publish player action to NATS
		event := map[string]interface{}{
			"event_id":       generateUUID(),
			"event_type":     "player.action",
			"timestamp":      time.Now().UnixMilli(),
			"source_service": "api-gateway",
			"data": map[string]interface{}{
				"player_id": c.playerID,
				"action":    msg.Payload,
			},
		}
		eventData, _ := json.Marshal(event)
		c.hub.nats.Publish("player.action", eventData)

	case "chat":
		// Publish chat message to NATS
		event := map[string]interface{}{
			"event_id":       generateUUID(),
			"event_type":     "player.chat",
			"timestamp":      time.Now().UnixMilli(),
			"source_service": "api-gateway",
			"data": map[string]interface{}{
				"player_id": c.playerID,
				"message":   msg.Payload["message"],
				"channel":   msg.Payload["channel"],
			},
		}
		eventData, _ := json.Marshal(event)
		c.hub.nats.Publish("player.chat", eventData)

	default:
		c.logger.Warnf("Unknown message type: %s", msg.Type)
	}
}

// Start starts the client's read and write pumps
func (c *Client) Start() {
	go c.writePump()
	go c.readPump()
}

func generateUUID() string {
	// Simple UUID v4 generation (use proper library in production)
	return time.Now().Format("20060102150405") + "-" + string(time.Now().UnixNano())
}

package websocket

import (
	"encoding/json"
	"sync"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

// Hub maintains the set of active clients and broadcasts messages
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Inbound messages from clients
	broadcast chan []byte

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// NATS connection for event bus integration
	nats *nats.Conn

	// Logger
	logger *zap.SugaredLogger

	// Mutex for thread-safe map operations
	mu sync.RWMutex
}

// NewHub creates a new Hub
func NewHub(logger *zap.SugaredLogger, nc *nats.Conn) *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		nats:       nc,
		logger:     logger,
	}
}

// Run starts the hub's event loop
func (h *Hub) Run() {
	// Subscribe to relevant NATS topics to broadcast to clients
	h.subscribeToEvents()

	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			h.logger.Infof("Client connected: %s (total: %d)", client.playerID, len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
			h.logger.Infof("Client disconnected: %s (total: %d)", client.playerID, len(h.clients))

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					// Client's send buffer is full, close it
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// subscribeToEvents subscribes to NATS topics and forwards to WebSocket clients
func (h *Hub) subscribeToEvents() {
	// Subscribe to all game events
	topics := []string{
		"combat.*",
		"evolution.*",
		"boss.*",
		"player.*",
		"world.*",
		"faction.*",
		"trading.*",
		"pvp.*",
	}

	for _, topic := range topics {
		topicCopy := topic
		_, err := h.nats.Subscribe(topicCopy, func(msg *nats.Msg) {
			h.handleNATSMessage(msg)
		})
		if err != nil {
			h.logger.Errorf("Failed to subscribe to %s: %v", topicCopy, err)
		} else {
			h.logger.Infof("Subscribed to NATS topic: %s", topicCopy)
		}
	}
}

// handleNATSMessage processes NATS messages and broadcasts to WebSocket clients
func (h *Hub) handleNATSMessage(msg *nats.Msg) {
	// Parse event
	var event map[string]interface{}
	if err := json.Unmarshal(msg.Data, &event); err != nil {
		h.logger.Errorf("Failed to unmarshal NATS message: %v", err)
		return
	}

	// Add subject to event for client routing
	event["subject"] = msg.Subject

	// Re-serialize
	data, err := json.Marshal(event)
	if err != nil {
		h.logger.Errorf("Failed to marshal event: %v", err)
		return
	}

	// Broadcast to all connected clients
	h.broadcast <- data
}

// BroadcastToPlayer sends a message to a specific player
func (h *Hub) BroadcastToPlayer(playerID string, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		if client.playerID == playerID {
			select {
			case client.send <- message:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

// BroadcastToAll sends a message to all connected clients
func (h *Hub) BroadcastToAll(message []byte) {
	h.broadcast <- message
}

// GetConnectedPlayerCount returns the number of connected players
func (h *Hub) GetConnectedPlayerCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// RegisterClient registers a client with the hub
func (h *Hub) RegisterClient(client *Client) {
	h.register <- client
}

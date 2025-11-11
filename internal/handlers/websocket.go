package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	ws "github.com/toddllm/rabbit-api-gateway/internal/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// In production, check origin properly
		return true
	},
}

// HandleWebSocket handles WebSocket connection upgrades
func HandleWebSocket(c *gin.Context, hub *ws.Hub, logger *zap.SugaredLogger) {
	// Get player ID from query or JWT token
	playerID := c.Query("player_id")
	if playerID == "" {
		// Try to get from JWT claims if auth is enabled
		if claims, exists := c.Get("claims"); exists {
			if jwtClaims, ok := claims.(map[string]interface{}); ok {
				if id, exists := jwtClaims["player_id"]; exists {
					playerID = id.(string)
				}
			}
		}
	}

	if playerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "player_id required"})
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Errorf("Failed to upgrade WebSocket: %v", err)
		return
	}

	// Create client and start pumps
	client := ws.NewClient(hub, conn, playerID, logger)
	hub.RegisterClient(client)
	client.Start()

	logger.Infof("WebSocket connection established for player: %s", playerID)
}

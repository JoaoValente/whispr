package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"backend/microservices/gateway/api/controllers"
)

func SetupWebSocketRoutes(router *gin.Engine, gatewayController *controllers.GatewayController, upgrader *websocket.Upgrader) {
	// WebSocket endpoint
	router.GET("/ws", func(c *gin.Context) {
		gatewayController.HandleWebSocket(c.Writer, c.Request, upgrader)
	})
}

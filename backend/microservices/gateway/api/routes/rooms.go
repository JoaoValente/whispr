package routes

import (
	"github.com/gin-gonic/gin"
	"backend/microservices/gateway/api/controllers"
)

func SetupRoomRoutes(router *gin.RouterGroup, gatewayController *controllers.GatewayController) {
	rooms := router.Group("/rooms")
	{
		rooms.GET("", gatewayController.GetRooms)
		rooms.POST("", gatewayController.CreateRoom)
		rooms.GET("/:id/messages", gatewayController.GetMessages)
	}
}

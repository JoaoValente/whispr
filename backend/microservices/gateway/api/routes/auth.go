package routes

import (
	"github.com/gin-gonic/gin"
	"backend/microservices/gateway/api/controllers"
)

func SetupAuthRoutes(router *gin.RouterGroup, gatewayController *controllers.GatewayController) {
	auth := router.Group("/auth")
	{
		auth.POST("/login", gatewayController.Login)
		auth.POST("/register", gatewayController.Register)
	}
}

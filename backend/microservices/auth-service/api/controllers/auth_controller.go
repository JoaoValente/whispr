package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/microservices/auth-service/api/services"
	"backend/microservices/auth-service/api/models"
)

type AuthController struct {
	service *services.AuthService
}

func NewAuthController(service *services.AuthService) *AuthController {
	return &AuthController{
		service: service,
	}
}

func (ac *AuthController) Login(c *gin.Context) {
	var req models.AuthServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Process login through RabbitMQ
	err := ac.service.HandleLogin(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return success (in real implementation, wait for response)
	c.JSON(http.StatusOK, gin.H{
		"message": "Login request processed",
		"status":  "success",
	})
}

func (ac *AuthController) Register(c *gin.Context) {
	var req models.AuthServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Process registration through RabbitMQ
	err := ac.service.HandleRegister(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return success (in real implementation, wait for response)
	c.JSON(http.StatusCreated, gin.H{
		"message": "Registration request processed",
		"status":  "success",
	})
}

func (ac *AuthController) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "auth-service",
		"version": "1.0.0",
	})
}

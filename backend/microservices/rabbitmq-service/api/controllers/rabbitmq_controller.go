package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/microservices/rabbitmq-service/api/services"
	"backend/microservices/rabbitmq-service/api/models"
)

type RabbitMQController struct {
	service *services.RabbitMQService
}

func NewRabbitMQController(service *services.RabbitMQService) *RabbitMQController {
	return &RabbitMQController{
		service: service,
	}
}

func (rc *RabbitMQController) GetStats(c *gin.Context) {
	stats := rc.service.GetRabbitMQStats()
	c.JSON(http.StatusOK, stats)
}

func (rc *RabbitMQController) GetRoutingRules(c *gin.Context) {
	rules := rc.service.GetRoutingRules()
	c.JSON(http.StatusOK, gin.H{
		"routing_rules": rules,
		"count":         len(rules),
	})
}

func (rc *RabbitMQController) PublishMessage(c *gin.Context) {
	var msgReq models.MessageRequest
	if err := c.ShouldBindJSON(&msgReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := rc.service.PublishMessage(msgReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (rc *RabbitMQController) HealthCheck(c *gin.Context) {
	// Simple health check
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "rabbitmq-management",
		"version": "1.0.0",
	})
}

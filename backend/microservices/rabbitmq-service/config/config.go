package config

import (
	"os"
)

type Config struct {
	Port        string
	RabbitMQURL string
	MongoDBURL  string
	JWTSecret   string
	Environment string
}

func LoadConfig() *Config {
	return &Config{
		Port:        getEnv("PORT", "8083"),
		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		MongoDBURL:  getEnv("MONGODB_URL", "mongodb://localhost:27017"),
		JWTSecret:   getEnv("JWT_SECRET", "your-secret-key"),
		Environment: getEnv("ENVIRONMENT", "development"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

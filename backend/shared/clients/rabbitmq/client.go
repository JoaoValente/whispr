package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Client struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

type Message struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
	Source    string      `json:"source"`
}

// Event types for microservices communication
const (
	EventUserRegistered = "user.registered"
	EventUserLogin      = "user.login"
	EventRoomCreated    = "room.created"
	EventRoomJoined     = "room.joined"
	EventMessageSent    = "message.sent"
	EventUserConnected  = "user.connected"
	EventUserDisconnected = "user.disconnected"
)

// Queue names for different services - updated naming pattern
const (
	QueueAuth    = "chat.auth"
	QueueRoom    = "chat.rooms"
	QueueMessage = "chat.messages"
	QueueGateway = "chat.gateway"
)

// NewClient creates a new RabbitMQ client
func NewClient(url string) (*Client, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open a channel: %w", err)
	}

	return &Client{
		conn:    conn,
		channel: ch,
	}, nil
}

// Close closes the RabbitMQ connection
func (c *Client) Close() error {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// DeclareQueue declares a queue
func (c *Client) DeclareQueue(queueName string) error {
	_, err := c.channel.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	return err
}

// PublishMessage publishes a message to a queue
func (c *Client) PublishMessage(queueName string, message interface{}) error {
	msg := Message{
		Type:      "message",
		Payload:   message,
		Timestamp: time.Now(),
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = c.channel.PublishWithContext(
		ctx,
		"",        // exchange
		queueName, // routing key
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}

// PublishEvent publishes an event to a specific queue
func (c *Client) PublishEvent(queueName, eventType string, payload interface{}) error {
	msg := Message{
		Type:      eventType,
		Payload:   payload,
		Timestamp: time.Now(),
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = c.channel.PublishWithContext(
		ctx,
		"",        // exchange
		queueName, // routing key
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	log.Printf("Published event %s to queue %s", eventType, queueName)
	return nil
}

// ConsumeMessages consumes messages from a queue
func (c *Client) ConsumeMessages(queueName string, handler func(Message) error) error {
	msgs, err := c.channel.Consume(
		queueName, // queue
		"",        // consumer
		false,     // auto-ack
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
	if err != nil {
		return fmt.Errorf("failed to register a consumer: %w", err)
	}

	go func() {
		for d := range msgs {
			var msg Message
			if err := json.Unmarshal(d.Body, &msg); err != nil {
				log.Printf("Error unmarshaling message: %v", err)
				d.Nack(false, false)
				continue
			}

			if err := handler(msg); err != nil {
				log.Printf("Error handling message: %v", err)
				d.Nack(false, false)
				continue
			}

			d.Ack(false)
		}
	}()

	log.Printf("Started consuming messages from queue: %s", queueName)
	return nil
}

// CreateExchange creates an exchange
func (c *Client) CreateExchange(exchangeName, exchangeType string) error {
	return c.channel.ExchangeDeclare(
		exchangeName, // name
		exchangeType, // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
}

// BindQueue binds a queue to an exchange
func (c *Client) BindQueue(queueName, exchangeName, routingKey string) error {
	return c.channel.QueueBind(
		queueName,    // queue name
		routingKey,   // routing key
		exchangeName, // exchange
		false,
		nil,
	)
}

// InitializeQueues creates all necessary queues for the chat application
func (c *Client) InitializeQueues() error {
	queues := []string{
		QueueAuth,
		QueueRoom,
		QueueMessage,
		QueueGateway,
	}

	for _, queueName := range queues {
		if err := c.DeclareQueue(queueName); err != nil {
			return fmt.Errorf("failed to declare queue %s: %w", queueName, err)
		}
		log.Printf("Queue %s declared successfully", queueName)
	}

	// Create the main chat exchange
	if err := c.CreateExchange("chat_exchange", "topic"); err != nil {
		return fmt.Errorf("failed to create chat exchange: %w", err)
	}

	// Bind queues to exchange with routing keys
	bindings := map[string]string{
		QueueAuth:    "auth.*",
		QueueRoom:    "rooms.*",
		QueueMessage: "messages.*",
		QueueGateway: "gateway.*",
	}

	for queueName, routingKey := range bindings {
		if err := c.BindQueue(queueName, "chat_exchange", routingKey); err != nil {
			return fmt.Errorf("failed to bind queue %s: %w", queueName, err)
		}
		log.Printf("Queue %s bound to exchange with routing key %s", queueName, routingKey)
	}

	return nil
}

package models

import "time"

// RabbitMQ Management models
type QueueInfo struct {
	Name         string `json:"name"`
	Messages     int    `json:"messages"`
	Consumers    int    `json:"consumers"`
	State        string `json:"state"`
	Durable      bool   `json:"durable"`
	AutoDelete   bool   `json:"auto_delete"`
	MessageStats struct {
		Publish      int64 `json:"publish"`
		Deliver      int64 `json:"deliver"`
		DeliverNoAck int64 `json:"deliver_no_ack"`
		Get          int64 `json:"get"`
		GetNoAck     int64 `json:"get_no_ack"`
	} `json:"message_stats"`
}

type ExchangeInfo struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Durable      bool   `json:"durable"`
	AutoDelete   bool   `json:"auto_delete"`
	Internal     bool   `json:"internal"`
	MessageStats struct {
		PublishIn  int64 `json:"publish_in"`
		PublishOut int64 `json:"publish_out"`
	} `json:"message_stats"`
}

type ConnectionInfo struct {
	Name       string    `json:"name"`
	User       string    `json:"user"`
	State      string    `json:"state"`
	Host       string    `json:"host"`
	Port       int       `json:"port"`
	ConnectedAt time.Time `json:"connected_at"`
	Channels   int       `json:"channels"`
}

type RabbitMQStats struct {
	Queues      []QueueInfo      `json:"queues"`
	Exchanges   []ExchangeInfo   `json:"exchanges"`
	Connections []ConnectionInfo `json:"connections"`
	TotalMessages int64          `json:"total_messages"`
	TotalConsumers int           `json:"total_consumers"`
	NodeInfo    NodeInfo         `json:"node_info"`
}

type NodeInfo struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Running     bool   `json:"running"`
	MemoryUsed  int64  `json:"mem_used"`
	MemoryLimit int64  `json:"mem_limit"`
	DiskFree    int64  `json:"disk_free"`
	Uptime      int64  `json:"uptime"`
}

// Message routing models
type RoutingRule struct {
	ID          string `json:"id"`
	Exchange    string `json:"exchange"`
	RoutingKey  string `json:"routing_key"`
	Queue       string `json:"queue"`
	Enabled     bool   `json:"enabled"`
	Description string `json:"description"`
}

type MessageRequest struct {
	Exchange    string                 `json:"exchange"`
	RoutingKey  string                 `json:"routing_key"`
	Message     map[string]interface{} `json:"message"`
	Properties  map[string]string      `json:"properties,omitempty"`
}

type MessageResponse struct {
	Success    bool   `json:"success"`
	MessageID  string `json:"message_id,omitempty"`
	Error      string `json:"error,omitempty"`
	Timestamp  string `json:"timestamp"`
}

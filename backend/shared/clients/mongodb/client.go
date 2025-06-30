package mongodb

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/bson"
)

type Client struct {
	client   *mongo.Client
	database *mongo.Database
}

// NewClient creates a new MongoDB client
func NewClient(uri, databaseName string) (*Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Test the connection
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database := client.Database(databaseName)

	return &Client{
		client:   client,
		database: database,
	}, nil
}

// Close closes the MongoDB connection
func (c *Client) Close(ctx context.Context) error {
	return c.client.Disconnect(ctx)
}

// GetDatabase returns the database instance
func (c *Client) GetDatabase() *mongo.Database {
	return c.database
}

// GetCollection returns a collection from the database
func (c *Client) GetCollection(name string) *mongo.Collection {
	return c.database.Collection(name)
}

// CreateIndex creates an index on a collection
func (c *Client) CreateIndex(collectionName string, indexModel mongo.IndexModel) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := c.GetCollection(collectionName)
	_, err := collection.Indexes().CreateOne(ctx, indexModel)
	return err
}

// InsertOne inserts a single document
func (c *Client) InsertOne(collectionName string, document interface{}) (*mongo.InsertOneResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := c.GetCollection(collectionName)
	return collection.InsertOne(ctx, document)
}

// InsertMany inserts multiple documents
func (c *Client) InsertMany(collectionName string, documents []interface{}) (*mongo.InsertManyResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := c.GetCollection(collectionName)
	return collection.InsertMany(ctx, documents)
}

// FindOne finds a single document
func (c *Client) FindOne(collectionName string, filter bson.M, result interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := c.GetCollection(collectionName)
	return collection.FindOne(ctx, filter).Decode(result)
}

// Find finds multiple documents
func (c *Client) Find(collectionName string, filter bson.M, results interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := c.GetCollection(collectionName)
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	return cursor.All(ctx, results)
}

// UpdateOne updates a single document
func (c *Client) UpdateOne(collectionName string, filter bson.M, update bson.M) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := c.GetCollection(collectionName)
	return collection.UpdateOne(ctx, filter, update)
}

// UpdateMany updates multiple documents
func (c *Client) UpdateMany(collectionName string, filter bson.M, update bson.M) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := c.GetCollection(collectionName)
	return collection.UpdateMany(ctx, filter, update)
}

// DeleteOne deletes a single document
func (c *Client) DeleteOne(collectionName string, filter bson.M) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := c.GetCollection(collectionName)
	return collection.DeleteOne(ctx, filter)
}

// DeleteMany deletes multiple documents
func (c *Client) DeleteMany(collectionName string, filter bson.M) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := c.GetCollection(collectionName)
	return collection.DeleteMany(ctx, filter)
}

// Aggregate performs an aggregation operation
func (c *Client) Aggregate(collectionName string, pipeline []bson.M, results interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := c.GetCollection(collectionName)
	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	return cursor.All(ctx, results)
}

// CountDocuments counts documents in a collection
func (c *Client) CountDocuments(collectionName string, filter bson.M) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := c.GetCollection(collectionName)
	return collection.CountDocuments(ctx, filter)
}

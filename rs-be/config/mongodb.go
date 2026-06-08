package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var mongoClient *mongo.Client
var mongoDB *mongo.Database

// InitMongoDB connects to MongoDB using MONGO_URI env var.
// MONGO_DB_NAME env var selects the database (defaults to "rs_db").
func InitMongoDB() *mongo.Database {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		log.Fatal("FATAL: MONGO_URI environment variable is not set")
	}

	dbName := os.Getenv("MONGO_DB_NAME")
	if dbName == "" {
		dbName = "rs_db"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		log.Fatalf("FATAL: Failed to connect to MongoDB: %v", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("FATAL: MongoDB ping failed: %v", err)
	}

	fmt.Println("[MongoDB] Connected successfully")
	mongoClient = client
	mongoDB = client.Database(dbName)
	return mongoDB
}

// GetCollection returns a named collection from the shared MongoDB database.
func GetCollection(name string) *mongo.Collection {
	return mongoDB.Collection(name)
}

// GetMongoClient returns the raw MongoDB client (useful for graceful shutdown).
func GetMongoClient() *mongo.Client {
	return mongoClient
}

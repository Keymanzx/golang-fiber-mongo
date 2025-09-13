package config

import (
	"context"
	"gofiber-mongo-app/src/utils"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func ConnectMongo() {
	uri := os.Getenv("MONGO_URI")
	dbName := os.Getenv("MONGO_DB")

	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	if dbName == "" {
		dbName = "dev"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Use the modern mongo.Connect method
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		utils.Fatal("Failed to connect to MongoDB: %v", err)
	}

	// Test the connection
	err = client.Ping(ctx, nil)
	if err != nil {
		utils.Fatal("Failed to ping MongoDB: %v", err)
	}

	DB = client.Database(dbName)
	utils.Info("✅ Connected to MongoDB: %s, Database: %s", uri, dbName)
}

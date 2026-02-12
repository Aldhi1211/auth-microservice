package config

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ConnectDB() *mongo.Database {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found")
    }

    mongoURI := os.Getenv("MONGO_URI")
    dbName := os.Getenv("MONGO_DB")

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
    if err != nil {
        log.Fatal("Error connecting to MongoDB:", err)
    }

    // Ping untuk memastikan koneksi berhasil
    if err := client.Ping(ctx, nil); err != nil {
        log.Fatal("Error pinging MongoDB:", err)
    }

    log.Println("✅ Connected to MongoDB:", dbName)
    return client.Database(dbName)
}

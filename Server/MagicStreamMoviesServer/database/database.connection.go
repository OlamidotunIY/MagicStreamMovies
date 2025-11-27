package database

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func DBinstance() *mongo.Client {
	err := godotenv.Load(".env")

	if err != nil {
		log.Println("Error loading .env file:", err)
	}

	MongoDB := os.Getenv("MONGODB_URI")

	if MongoDB == "" {
		log.Fatal("MONGODB_URI not set in .env file")
	}

	fmt.Println("Connecting to MongoDB at", MongoDB)

	clientOptions := options.Client().ApplyURI(MongoDB)

	client, err := mongo.Connect(clientOptions)

	if err != nil {
		log.Fatal("Error connecting to MongoDB:", err)
	}

	return client
}

var Client *mongo.Client = DBinstance()

func OpenCollection(collectionName string) *mongo.Collection {
	err := godotenv.Load(".env")

	if err != nil {
		log.Println("Error loading .env file:", err)
	}

	databaseName := os.Getenv("DATABASE_NAME")

	if databaseName == "" {
		log.Fatal("DATABASE_NAME not set in .env file")
	}

	fmt.Println("Using database:", databaseName)

	collection := Client.Database(databaseName).Collection(collectionName)

	if collection == nil {
		log.Fatalf("Collection %s not found in database %s", collectionName, databaseName)
	}

	return collection
}

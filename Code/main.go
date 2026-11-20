package main

import (
	"context"
	"log"

	"books-api/handler"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func main() {
	// Load AWS configuration from the Lambda environment.
	//
	// Inside Lambda, this automatically uses:
	// - The Lambda AWS region
	// - The Lambda execution role
	cfg, err := config.LoadDefaultConfig(context.Background())

	if err != nil {
		log.Fatalf("failed to load AWS configuration: %v", err)
	}

	// Create a DynamoDB client using that configuration.
	dynamoDBClient := dynamodb.NewFromConfig(cfg)

	// Give the DynamoDB client to our handler.
	booksHandler := handler.New(dynamoDBClient)

	// Start Lambda using the handler's Handle method.
	lambda.Start(booksHandler.Handle)
}

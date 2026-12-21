package handler

import (
	"books-api/utils"
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"sort"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
)

// Client defines the DynamoDB operations our application needs.
type Client interface {
	Scan(
		ctx context.Context,
		params *dynamodb.ScanInput,
		optFns ...func(*dynamodb.Options),
	) (*dynamodb.ScanOutput, error)

	PutItem(
		ctx context.Context,
		params *dynamodb.PutItemInput,
		optFns ...func(*dynamodb.Options),
	) (*dynamodb.PutItemOutput, error)

	UpdateItem(
		ctx context.Context,
		params *dynamodb.UpdateItemInput,
		optFns ...func(*dynamodb.Options),
	) (*dynamodb.UpdateItemOutput, error)

	DeleteItem(
		ctx context.Context,
		params *dynamodb.DeleteItemInput,
		optFns ...func(*dynamodb.Options),
	) (*dynamodb.DeleteItemOutput, error)
}

// Handler contains the dependencies needed by our API.
type Handler struct {
	dynamoDB  Client
	tableName string
}

// New creates a new Handler.
func New(dynamoDB Client) *Handler {
	return &Handler{
		dynamoDB:  dynamoDB,
		tableName: os.Getenv("BOOKS_TABLE_NAME"),
	}
}

// Handle receives requests from API Gateway.
func (h *Handler) Handle(
	ctx context.Context,
	request events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {

	method := request.RequestContext.HTTP.Method

	switch method {
	case "GET":
		return h.getBooks(ctx)

	case "POST":
		return h.createBook(ctx, request)

	case "PUT":
		return h.updateBook(ctx, request)

	case "DELETE":
		return h.deleteBook(ctx, request)

	default:
		return jsonResponse(
			404,
			map[string]string{
				"message": "Not Found",
			},
		)
	}
}

// getBooks retrieves all books from DynamoDB.
func (h *Handler) getBooks(
	ctx context.Context,
) (events.APIGatewayV2HTTPResponse, error) {

	var books []utils.Book
	var lastKey map[string]types.AttributeValue

	// Scan all pages so books aren't omitted after DynamoDB's
	// 1 MB response limit.
	for {
		result, err := h.dynamoDB.Scan(
			ctx,
			&dynamodb.ScanInput{
				TableName:         &h.tableName,
				ExclusiveStartKey: lastKey,
			},
		)

		if err != nil {
			log.Printf("DynamoDB Scan failed: %v", err)

			return jsonResponse(
				500,
				map[string]string{
					"message": "Failed to retrieve books",
				},
			)
		}

		var pageBooks []utils.Book

		err = attributevalue.UnmarshalListOfMaps(
			result.Items,
			&pageBooks,
		)

		if err != nil {
			return jsonResponse(
				500,
				map[string]string{
					"message": "Failed to process books",
				},
			)
		}

		books = append(books, pageBooks...)

		lastKey = result.LastEvaluatedKey

		if len(lastKey) == 0 {
			break
		}
	}

	// Sort books by creation time, oldest first.
	// If timestamps are identical, sort by ID for consistency.
	sort.Slice(books, func(i, j int) bool {
		if books[i].CreatedAt == books[j].CreatedAt {
			return books[i].ID < books[j].ID
		}

		return books[i].CreatedAt < books[j].CreatedAt
	})

	// Return [] instead of null when DynamoDB is empty.
	if books == nil {
		books = []utils.Book{}
	}

	return jsonResponse(200, books)
}

// createBook receives JSON from POST /books
// and stores the book in DynamoDB.
func (h *Handler) createBook(
	ctx context.Context,
	request events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {

	// Clients only provide title and author.
	var input struct {
		Title  string `json:"title"`
		Author string `json:"author"`
	}

	err := json.Unmarshal(
		[]byte(request.Body),
		&input,
	)

	if err != nil {
		return jsonResponse(
			400,
			map[string]string{
				"message": "Invalid request body",
			},
		)
	}

	// Validate required fields.
	if input.Title == "" || input.Author == "" {
		return jsonResponse(
			400,
			map[string]string{
				"message": "title and author are required",
			},
		)
	}

	// Generate a UUID and creation timestamp automatically.
	book := utils.Book{
		ID:        uuid.NewString(),
		Title:     input.Title,
		Author:    input.Author,
		CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
	}

	// Convert Book into DynamoDB attributes.
	item, err := attributevalue.MarshalMap(book)

	if err != nil {
		return jsonResponse(
			500,
			map[string]string{
				"message": "Failed to process book",
			},
		)
	}

	// Save the book only if its ID does not already exist.
	_, err = h.dynamoDB.PutItem(
		ctx,
		&dynamodb.PutItemInput{
			TableName: &h.tableName,
			Item:      item,

			ConditionExpression: aws.String(
				"attribute_not_exists(id)",
			),
		},
	)

	if err != nil {
		var conditionalErr *types.ConditionalCheckFailedException

		if errors.As(err, &conditionalErr) {
			return jsonResponse(
				409,
				map[string]string{
					"message": "Book with this ID already exists",
				},
			)
		}

		log.Printf(
			"DynamoDB PutItem failed. Table=%s Error=%v",
			h.tableName,
			err,
		)

		return jsonResponse(
			500,
			map[string]string{
				"message": "Failed to create book",
			},
		)
	}

	return jsonResponse(201, book)
}

// updateBook updates an existing book in DynamoDB.
func (h *Handler) updateBook(
	ctx context.Context,
	request events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {

	var book utils.Book

	// Convert incoming JSON into our Book struct.
	err := json.Unmarshal([]byte(request.Body), &book)

	if err != nil {
		return jsonResponse(
			400,
			map[string]string{
				"message": "Invalid request body",
			},
		)
	}

	// Validate required fields.
	if book.ID == "" ||
		book.Title == "" ||
		book.Author == "" {

		return jsonResponse(
			400,
			map[string]string{
				"message": "id, title and author are required",
			},
		)
	}

	// Update title and author only.
	// Keep the original ID and createdAt timestamp.
	_, err = h.dynamoDB.UpdateItem(
		ctx,
		&dynamodb.UpdateItemInput{
			TableName: &h.tableName,

			Key: map[string]types.AttributeValue{
				"id": &types.AttributeValueMemberS{
					Value: book.ID,
				},
			},

			UpdateExpression: aws.String(
				"SET title = :title, author = :author",
			),

			ConditionExpression: aws.String(
				"attribute_exists(id)",
			),

			ExpressionAttributeValues: map[string]types.AttributeValue{
				":title": &types.AttributeValueMemberS{
					Value: book.Title,
				},
				":author": &types.AttributeValueMemberS{
					Value: book.Author,
				},
			},
		},
	)

	if err != nil {
		var conditionalErr *types.ConditionalCheckFailedException

		// Return 404 if the book does not exist.
		if errors.As(err, &conditionalErr) {
			return jsonResponse(
				404,
				map[string]string{
					"message": "Book not found",
				},
			)
		}

		log.Printf(
			"DynamoDB UpdateItem failed. Table=%s Error=%v",
			h.tableName,
			err,
		)

		return jsonResponse(
			500,
			map[string]string{
				"message": "Failed to update book",
			},
		)
	}

	return jsonResponse(
		200,
		map[string]string{
			"message": "Book updated successfully",
		},
	)
}

// deleteBook deletes an existing book from DynamoDB.
func (h *Handler) deleteBook(
	ctx context.Context,
	request events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {

	// API Gateway extracts {id} from DELETE /books/{id}.
	id := request.PathParameters["id"]

	if id == "" {
		return jsonResponse(
			400,
			map[string]string{
				"message": "book id is required",
			},
		)
	}

	// Delete the book using its UUID string.
	_, err := h.dynamoDB.DeleteItem(
		ctx,
		&dynamodb.DeleteItemInput{
			TableName: &h.tableName,

			Key: map[string]types.AttributeValue{
				"id": &types.AttributeValueMemberS{
					Value: id,
				},
			},

			ConditionExpression: aws.String(
				"attribute_exists(id)",
			),
		},
	)

	if err != nil {
		var conditionalErr *types.ConditionalCheckFailedException

		// Return 404 if the book does not exist.
		if errors.As(err, &conditionalErr) {
			return jsonResponse(
				404,
				map[string]string{
					"message": "Book not found",
				},
			)
		}

		log.Printf(
			"DynamoDB DeleteItem failed. Table=%s Error=%v",
			h.tableName,
			err,
		)

		return jsonResponse(
			500,
			map[string]string{
				"message": "Failed to delete book",
			},
		)
	}

	return jsonResponse(
		200,
		map[string]string{
			"message": "Book deleted successfully",
		},
	)
}

// jsonResponse creates a standard JSON response for API Gateway.
func jsonResponse(
	statusCode int,
	value any,
) (events.APIGatewayV2HTTPResponse, error) {

	body, err := json.Marshal(value)

	if err != nil {
		return events.APIGatewayV2HTTPResponse{
			StatusCode: 500,
			Headers: map[string]string{
				"Content-Type": "application/json",
			},
			Body: `{"message":"Failed to create response"}`,
		}, nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: statusCode,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(body),
	}, nil
}

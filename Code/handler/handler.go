package handler

import (
	"books-api/utils"
	"context"
	"encoding/json"
	"log"
	"os"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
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

	result, err := h.dynamoDB.Scan(
		ctx,
		&dynamodb.ScanInput{
			TableName: &h.tableName,
		},
	)

	if err != nil {
		return jsonResponse(
			500,
			map[string]string{
				"message": "Failed to retrieve books",
			},
		)
	}

	var books []utils.Book

	err = attributevalue.UnmarshalListOfMaps(
		result.Items,
		&books,
	)

	if err != nil {
		return jsonResponse(
			500,
			map[string]string{
				"message": "Failed to process books",
			},
		)
	}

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

	var book utils.Book

	// Convert JSON request body into a Go Book.
	err := json.Unmarshal(
		[]byte(request.Body),
		&book,
	)

	if err != nil {
		return jsonResponse(
			400,
			map[string]string{
				"message": "Invalid request body",
			},
		)
	}

	// Basic validation.
	if book.ID == 0 ||
		book.Title == "" ||
		book.Author == "" {

		return jsonResponse(
			400,
			map[string]string{
				"message": "id, title and author are required",
			},
		)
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

	// Save book into DynamoDB.
	_, err = h.dynamoDB.PutItem(
		ctx,
		&dynamodb.PutItemInput{
			TableName: &h.tableName,
			Item:      item,
		},
	)

	if err != nil {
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

// jsonResponse creates a standard JSON response
// for API Gateway.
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
	if book.ID == 0 ||
		book.Title == "" ||
		book.Author == "" {

		return jsonResponse(
			400,
			map[string]string{
				"message": "id, title and author are required",
			},
		)
	}

	// Update the title and author of the book
	// identified by the DynamoDB partition key "id".
	_, err = h.dynamoDB.UpdateItem(
		ctx,
		&dynamodb.UpdateItemInput{
			TableName: &h.tableName,

			Key: map[string]types.AttributeValue{
				"id": &types.AttributeValueMemberN{
					Value: strconv.Itoa(book.ID),
				},
			},

			UpdateExpression: aws.String(
				"SET title = :title, author = :author",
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

	return jsonResponse(200, book)
}

func (h *Handler) deleteBook(
	ctx context.Context,
	request events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {

	// API Gateway extracts {id} from:
	//
	// DELETE /books/{id}
	idString := request.PathParameters["id"]

	if idString == "" {
		return jsonResponse(
			400,
			map[string]string{
				"message": "book id is required",
			},
		)
	}

	// Path parameters arrive as strings.
	//
	// Our DynamoDB ID is a number, so convert:
	//
	// "1" -> 1
	id, err := strconv.Atoi(idString)

	if err != nil {
		return jsonResponse(
			400,
			map[string]string{
				"message": "book id must be a number",
			},
		)
	}

	// Delete the item using its partition key.
	_, err = h.dynamoDB.DeleteItem(
		ctx,
		&dynamodb.DeleteItemInput{
			TableName: &h.tableName,

			Key: map[string]types.AttributeValue{
				"id": &types.AttributeValueMemberN{
					Value: strconv.Itoa(id),
				},
			},
		},
	)

	if err != nil {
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

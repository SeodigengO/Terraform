package utils

type Book struct {
	ID     int    `json:"id" dynamodbav:"id"`
	Title  string `json:"title" dynamodbav:"title"`
	Author string `json:"author" dynamondbav:"author"`
}

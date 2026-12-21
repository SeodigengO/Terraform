package utils

type Book struct {
	ID        string `json:"id" dynamodbav:"id"`
	Title     string `json:"title" dynamodbav:"title"`
	Author    string `json:"author" dynamodbav:"author"`
	CreatedAt string `json:"createdAt" dynamodbav:"createdAt"`
}

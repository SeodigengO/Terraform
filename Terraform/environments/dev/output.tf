output "books_api_url" {
  description = "Public URL for the GET /books endpoint"
  value       = module.apigateway.books_url
}

output "dynamodb_table_name" {
  description = "Name of the Books DynamoDB table"
  value       = module.dynamodb.table_name
}

output "dynamodb_table_arn" {
  description = "ARN of the Books DynamoDB table"
  value       = module.dynamodb.table_arn
}
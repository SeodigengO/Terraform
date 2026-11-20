output "api_id" {
  description = "ID of the API Gateway HTTP API"
  value       = aws_apigatewayv2_api.this.id
}

output "api_base_url" {
  description = "Base URL of the API Gateway stage"
  value       = aws_apigatewayv2_stage.this.invoke_url
}

output "books_url" {
  description = "Complete URL for the GET /books route"
  value       = "${aws_apigatewayv2_stage.this.invoke_url}/books"
}
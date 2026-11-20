output "lambda_arn" {
  value = aws_lambda_function.this.arn
}

output "lambda_invoke_arn" {
  description = "Invoke ARN used by API Gateway"
  value       = aws_lambda_function.this.invoke_arn
}

output "lambda_name" {
  value = aws_lambda_function.this.function_name
}

output "lambda_function_name" {
  description = "Name of the Lambda function"
  value       = aws_lambda_function.this.function_name
}
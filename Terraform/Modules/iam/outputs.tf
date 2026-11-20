output "role_arn" {
  description = "ARN of the IAM role used by the Lambda function"
  value       = aws_iam_role.lambda_role.arn
}

output "role_name" {
  description = "Name of the IAM role used by the Lambda function"
  value       = aws_iam_role.lambda_role.name
}

output "policy_arn" {
  description = "ARN of the Lambda logging policy"
  value       = aws_iam_policy.lambda_logging_policy.arn
}
variable "role_name" {
  description = "Name of the IAM role used by the Lambda function"
  type        = string
}

variable "policy_name" {
  description = "Name of the IAM policy that allows Lambda logging"
  type        = string
}

variable "dynamodb_table_arn" {
  description = "ARN of the DynamoDB table used by the Books Lambda"
  type        = string
}
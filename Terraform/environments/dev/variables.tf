variable "lambda_role_name" {
  description = "Name of the Lambda execution role"
  type        = string
}

variable "lambda_policy_name" {
  description = "Name of the Lambda CloudWatch logging policy"
  type        = string
}
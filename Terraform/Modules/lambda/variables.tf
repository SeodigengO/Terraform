variable "function_name" {
  type = string
}

variable "runtime" {
  type = string
}

variable "handler" {
  type = string
}

variable "timeout" {
  type = number
}

variable "role_arn" {
  type = string
}

variable "filename" {
  type = string
}

variable "table_name" {
  description = "Name of the DynamoDB table used by the Lambda"
  type        = string
}
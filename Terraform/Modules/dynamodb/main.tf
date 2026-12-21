resource "aws_dynamodb_table" "books" {
  name         = var.table_name
  billing_mode = var.billing_mode
  hash_key     = var.partition_key

  attribute {
    name = var.partition_key
    type = "S"
  }

  tags = {
    Environment = var.environment
  }
}
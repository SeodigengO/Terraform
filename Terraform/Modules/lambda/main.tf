resource "aws_lambda_function" "this" {
  function_name = var.function_name
  runtime       = var.runtime
  handler       = var.handler
  timeout       = var.timeout

  role     = var.role_arn
  filename = var.filename

  architectures = ["arm64"]

  source_code_hash = filebase64sha256(var.filename)
  
  environment {
    variables = {
      BOOKS_TABLE_NAME = var.table_name
    }
  }
}
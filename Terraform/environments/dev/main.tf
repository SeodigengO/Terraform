module "iam" {
  source = "../../modules/iam"

  role_name   = "book-service-role"
  policy_name = "book-service-logging-policy"

  dynamodb_table_arn = module.dynamodb.table_arn
}
module "dynamodb" {
  source = "../../modules/dynamodb"

  table_name    = "books-dev-v2"
  partition_key = "id"
  billing_mode  = "PAY_PER_REQUEST"
  environment   = "dev"
}
module "lambda" {
  source = "../../modules/lambda"

  function_name = "books-lambda"
  runtime       = "provided.al2023"
  handler       = "bootstrap"
  timeout       = 60
  role_arn      = module.iam.role_arn
  filename      = "../../../Code/book-service.zip"
  table_name    = module.dynamodb.table_name
}

module "apigateway" {
  source = "../../modules/apigateway"

  api_name   = "books-api"
  stage_name = "dev"

  lambda_invoke_arn    = module.lambda.lambda_invoke_arn
  lambda_function_name = module.lambda.lambda_function_name
}
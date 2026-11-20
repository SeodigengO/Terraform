# Creates the public HTTP API.
resource "aws_apigatewayv2_api" "this" {
  name          = var.api_name
  description   = "HTTP API for the Books Lambda service"
  protocol_type = "HTTP"
}



resource "aws_apigatewayv2_integration" "lambda" {
  api_id = aws_apigatewayv2_api.this.id

  integration_type       = "AWS_PROXY"
  integration_uri        = var.lambda_invoke_arn
  integration_method     = "POST"
  payload_format_version = "2.0"
}


resource "aws_apigatewayv2_route" "get_books" {
  api_id = aws_apigatewayv2_api.this.id

  route_key = "GET /books"

  target = "integrations/${aws_apigatewayv2_integration.lambda.id}"
}

resource "aws_apigatewayv2_route" "post_books" {
  api_id = aws_apigatewayv2_api.this.id

  route_key = "POST /books"

  target = "integrations/${aws_apigatewayv2_integration.lambda.id}"
}

resource "aws_apigatewayv2_route" "update_book" {
  api_id = aws_apigatewayv2_api.this.id

  route_key = "PUT /books"

  target = "integrations/${aws_apigatewayv2_integration.lambda.id}"
}

resource "aws_apigatewayv2_route" "delete_book" {
  api_id = aws_apigatewayv2_api.this.id

  route_key = "DELETE /books/{id}"

  target = "integrations/${aws_apigatewayv2_integration.lambda.id}"
}

resource "aws_apigatewayv2_stage" "this" {
  api_id = aws_apigatewayv2_api.this.id

  name        = var.stage_name
  auto_deploy = true
}



resource "aws_lambda_permission" "api_gateway" {
  statement_id  = "AllowApiGatewayInvoke"
  action        = "lambda:InvokeFunction"
  function_name = var.lambda_function_name
  principal     = "apigateway.amazonaws.com"

  source_arn = "${aws_apigatewayv2_api.this.execution_arn}/*/*"
}
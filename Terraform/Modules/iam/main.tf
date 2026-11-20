
data "aws_iam_policy_document" "lambda_trust_policy" {
  statement {
    effect = "Allow"

    actions = [
      "sts:AssumeRole"
    ]

    principals {
      type = "Service"

      identifiers = [
        "lambda.amazonaws.com"
      ]
    }
  }
}


resource "aws_iam_role" "lambda_role" {
  name = var.role_name

  assume_role_policy = data.aws_iam_policy_document.lambda_trust_policy.json
}


data "aws_iam_policy_document" "lambda_logging_policy" {
  statement {
    effect = "Allow"

    actions = [
      "logs:CreateLogGroup",
      "logs:CreateLogStream",
      "logs:PutLogEvents"
    ]

    resources = [
      "*"
    ]
  }
}



resource "aws_iam_policy" "lambda_logging_policy" {
  name        = var.policy_name
  description = "Allows the Books API Lambda to write logs to CloudWatch"

  policy = data.aws_iam_policy_document.lambda_logging_policy.json
}


resource "aws_iam_role_policy_attachment" "lambda_logging_attachment" {
  role       = aws_iam_role.lambda_role.name
  policy_arn = aws_iam_policy.lambda_logging_policy.arn
}

# Allows the Lambda to read books from DynamoDB
data "aws_iam_policy_document" "lambda_dynamodb_policy" {
  statement {
    effect = "Allow"

    actions = [
      "dynamodb:Scan",
      "dynamodb:GetItem",
      "dynamodb:PutItem",
      "dynamodb:UpdateItem",
      "dynamodb:DeleteItem"
    ]

    resources = [
      var.dynamodb_table_arn
    ]
  }
}
resource "aws_iam_policy" "lambda_dynamodb_policy" {
  name        = "${var.role_name}-dynamodb-policy"
  description = "Allows the Books Lambda to access DynamoDB"

  policy = data.aws_iam_policy_document.lambda_dynamodb_policy.json
}

resource "aws_iam_role_policy_attachment" "dynamodb_attachment" {
  role       = aws_iam_role.lambda_role.name
  policy_arn = aws_iam_policy.lambda_dynamodb_policy.arn
}
resource "aws_lambda_function" "this" {
  for_each = local.lambda_routes

  function_name = "${local.prefix}-${each.key}"

  role = var.lambda_role_arn

  runtime       = var.lambda_runtime
  handler       = var.lambda_handler
  architectures = [var.lambda_architecture]

  filename         = "${path.module}/../../build/${each.key}.zip"
  source_code_hash = filebase64sha256("${path.module}/../../build/${each.key}.zip")

  timeout     = var.lambda_timeout_seconds
  memory_size = var.lambda_memory_mb
}

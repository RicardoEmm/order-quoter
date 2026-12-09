locals {
  prefix = "order-quoter-${var.environment}"

  lambda_routes = {
    health = "GET /health"
  }
}

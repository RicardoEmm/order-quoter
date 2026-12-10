locals {
  prefix = "order-quoter-${var.environment}"

  lambda_routes = {
    health      = { method = "ANY", path = "/health" },
    get-product = { method = "ANY", path = "/products/{id}" },
    list        = { method = "ANY", path = "/products" },
    quote       = { method = "ANY", path = "/quotes" }
  }
}

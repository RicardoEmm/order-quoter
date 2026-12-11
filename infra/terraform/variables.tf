variable "project_name" {
  description = "Project Name"
  type        = string
  default     = "order-quoter"
}
variable "aws_region" {
  default = "Region of AWS"
  type    = string
}

variable "environment" {
  description = "Environment (dev, prod, etc.)"
  type        = string
}

variable "lambda_runtime" {
  description = "Runtime for lambdas"
  type        = string
  default     = "provided.al2023"
}

variable "lambda_handler" {
  description = "Handler use for lambdas"
  type        = string
  default     = "bootstrap"
}

variable "lambda_architecture" {
  description = "Architecture use for lambdas"
  type        = string
  default     = "arm64"
}

variable "lambda_role_arn" {
  description = "ARN from role execution for lambdas"
  type        = string
}

variable "lambda_timeout_seconds" {
  type    = number
  default = 10
}

variable "lambda_memory_mb" {
  type    = number
  default = 128
}

variable "log_retention_days" {
  type    = number
  default = 7
}

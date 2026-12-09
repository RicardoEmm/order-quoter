output "api_url" {
  description = "Base API URL"
  value       = aws_apigatewayv2_stage.dev.invoke_url
}

output "health_url" {
  description = "Endopoint to check health"
  value = [
    for name, route in local.lambda_routes : {
      name   = name
      method = route.method
      path   = route.path
      url    = "${aws_apigatewayv2_stage.dev.invoke_url}${route.path}"
    }
  ]
}

output "api_url" {
  description = "Base API URL"
  value       = aws_apigatewayv2_stage.dev.invoke_url
}

output "health_url" {
  description = "Endopoint to check health"
  value       = "${aws_apigatewayv2_stage.dev.invoke_url}/health"
}

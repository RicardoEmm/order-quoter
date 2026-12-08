package httpx

import (
	"encoding/json"

	"github.com/aws/aws-lambda-go/events"
)

func JSON(status int, payload any) events.APIGatewayV2HTTPResponse {
	body, _ := json.Marshal(payload)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: status,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(body),
	}
}

func Error(status int, code, message, requestID string) events.APIGatewayV2HTTPResponse {
	return JSON(status, map[string]string{"code": code, "message": message, "request_id": requestID})
}

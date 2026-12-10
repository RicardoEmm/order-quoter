package httpx

import (
	"encoding/json"

	"github.com/aws/aws-lambda-go/events"
)

type Detail struct {
	Field string `json:"field"`
	Issue string `json:"issue"`
}

type errorBody struct {
	Code      string   `json:"code"`
	Message   string   `json:"message"`
	Details   []Detail `json:"details"`
	RequestID string   `json:"request_id"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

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

func ErrorWithDetails(status int, code, message, requestID string, details []Detail) events.APIGatewayV2HTTPResponse {
	if details == nil {
		details = []Detail{}
	}

	return JSON(status, errorEnvelope{
		Error: errorBody{
			Code:      code,
			Message:   message,
			Details:   details,
			RequestID: requestID,
		},
	})
}

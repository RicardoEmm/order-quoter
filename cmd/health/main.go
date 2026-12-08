package main

import (
	"github.com/RicardoEmm/order-quoter/internal/handler"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	h := handler.NewHealthHandler()

	lambda.Start(h.Handle)
}

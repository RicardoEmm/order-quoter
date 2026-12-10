package main

import (
	"github.com/RicardoEmm/order-quoter/internal/domain/catalog"
	"github.com/RicardoEmm/order-quoter/internal/handler"
	"github.com/RicardoEmm/order-quoter/internal/service"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	svc := service.NewQuoteService(catalog.New())
	h := handler.NewCreateQuote(svc)

	lambda.Start(h.Handle)
}

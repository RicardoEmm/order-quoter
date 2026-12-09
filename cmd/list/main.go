package main

import (
	"github.com/RicardoEmm/order-quoter/internal/domain/catalog"
	"github.com/RicardoEmm/order-quoter/internal/handler"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	catalog := catalog.New()
	h := handler.NewList(catalog)

	lambda.Start(h.Handle)
}

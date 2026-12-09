package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/RicardoEmm/order-quoter/internal/domain/catalog"
	"github.com/RicardoEmm/order-quoter/internal/httpx"
	"github.com/aws/aws-lambda-go/events"
)

type GetProduct struct {
	catalog *catalog.Catalog
}

func NewGetProduct(c *catalog.Catalog) *GetProduct {
	return &GetProduct{catalog: c}
}

func (h *GetProduct) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if req.RequestContext.HTTP.Method != http.MethodGet {
		return httpx.Error(
			http.StatusMethodNotAllowed,
			"METHOD_NOT_ALLOWED",
			"Method not allowed",
			req.RequestContext.RequestID,
		), nil
	}

	id := req.PathParameters["id"]

	product, found := h.catalog.FindByID(id)

	if !found {
		return httpx.Error(
			http.StatusNotFound,
			"PRODUCT_NOT_FOUND",
			fmt.Sprintf("Product %s not exists", id),
			req.RequestContext.RequestID,
		), nil
	}

	return httpx.JSON(http.StatusOK, product), nil
}

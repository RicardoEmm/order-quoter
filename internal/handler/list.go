package handler

import (
	"context"
	"net/http"

	"github.com/RicardoEmm/order-quoter/internal/domain/catalog"
	"github.com/RicardoEmm/order-quoter/internal/httpx"
	"github.com/aws/aws-lambda-go/events"
)

type List struct {
	catalog *catalog.Catalog
}

func NewList(c *catalog.Catalog) *List {
	return &List{catalog: c}
}

func (h *List) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if req.RequestContext.HTTP.Method != http.MethodGet {
		return httpx.Error(
			http.StatusMethodNotAllowed,
			"METHOD_NOT_ALLOWED",
			"Method not allowed",
			req.RequestContext.RequestID,
		), nil
	}

	category := req.QueryStringParameters["category"]

	items := h.catalog.List(category)

	return httpx.JSON(http.StatusOK, map[string]any{
		"items": items,
		"count": len(items),
	}), nil
}

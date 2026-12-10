package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/RicardoEmm/order-quoter/internal/domain/quote"
	"github.com/RicardoEmm/order-quoter/internal/dto"
	"github.com/RicardoEmm/order-quoter/internal/httpx"
	"github.com/aws/aws-lambda-go/events"
)

type QuoteCalculator interface {
	Calculate(req quote.Request, quoteID string, now time.Time) (quote.Quote, error)
}

type CreateQuote struct {
	quotes QuoteCalculator
}

func NewCreateQuote(q QuoteCalculator) *CreateQuote {
	return &CreateQuote{quotes: q}
}

func (h *CreateQuote) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if req.RequestContext.HTTP.Method != http.MethodPost {
		return httpx.Error(
			http.StatusMethodNotAllowed,
			"METHOD_NOT_ALLOWED",
			"Method not allowed",
			req.RequestContext.RequestID,
		), nil
	}

	var input dto.QuoteRequest
	if err := json.Unmarshal([]byte(req.Body), &input); err != nil {
		return httpx.Error(http.StatusBadRequest, "INVALID_JSON", "Invalid JSON", req.RequestContext.RequestID), nil
	}

	result, err := h.quotes.Calculate(toDomain(input), req.RequestContext.RequestID, time.Now().UTC())
	if err != nil {
		return mapError(err, req.RequestContext.RequestID), nil
	}

	return httpx.JSON(http.StatusOK, toResponse(result)), nil
}

func toDomain(input dto.QuoteRequest) quote.Request {
	items := make([]quote.Item, 0, len(input.Items))
	for _, it := range input.Items {
		items = append(items, quote.Item{ProductID: it.ProductID, Quantity: it.Quantity})
	}
	return quote.Request{
		CustomerEmail: input.CustomerEmail,
		Items:         items,
		CouponCode:    input.CouponCode,
	}
}

func toResponse(q quote.Quote) dto.QuoteResponse {
	lines := make([]dto.QuoteLineResponse, 0, len(q.Lines))
	for _, l := range q.Lines {
		lines = append(lines, dto.QuoteLineResponse{
			ProductID:      l.ProductID,
			Name:           l.Name,
			Quantity:       l.Quantity,
			UnitPriceCents: l.UnitPriceCents,
			LineTotalCents: l.LineTotalCents,
		})
	}
	return dto.QuoteResponse{
		QuoteID:       q.QuoteID,
		CustomerEmail: q.CustomerEmail,
		Currency:      q.Currency,
		Items:         lines,
		SubtotalCents: q.SubtotalCents,
		DiscountCents: q.DiscountCents,
		TaxCents:      q.TaxCents,
		ShippingCents: q.ShippingCents,
		TotalCents:    q.TotalCents,
		CeatedAt:      q.CreatedAt,
	}
}

func mapError(err error, requestID string) events.APIGatewayV2HTTPResponse {
	var qErr *quote.Error
	if !errors.As(err, &qErr) {
		return httpx.Error(http.StatusInternalServerError, "INTERNAL_SERVER", "Internal error server", requestID)
	}

	status := http.StatusUnprocessableEntity
	if qErr.Code == quote.CodeValidation {
		status = http.StatusBadRequest
	}

	details := make([]httpx.Detail, 0, len(qErr.Details))
	for _, d := range qErr.Details {
		details = append(details, httpx.Detail{Field: d.Field, Issue: d.Issue})
	}

	return httpx.ErrorWithDetails(status, qErr.Code, qErr.Message, requestID, details)
}

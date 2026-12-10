package service

import (
	"fmt"
	"time"

	"github.com/RicardoEmm/order-quoter/internal/domain/catalog"
	"github.com/RicardoEmm/order-quoter/internal/domain/quote"
)

type ProductFinder interface {
	FindByID(id string) (catalog.Product, bool)
}

type QuoteService struct {
	products ProductFinder
}

func NewQuoteService(p ProductFinder) *QuoteService {
	return &QuoteService{products: p}
}

func (s *QuoteService) Calculate(req quote.Request, quoteID string, now time.Time) (quote.Quote, error) {
	if details := quote.Validate(req); len(details) > 0 {
		return quote.Quote{}, &quote.Error{
			Code:    quote.CodeValidation,
			Message: "Request has invalid fields",
			Details: details,
		}
	}

	lines := make([]quote.Line, 0, len(req.Items))
	subtotal := 0

	for i, it := range req.Items {
		field := fmt.Sprintf("items[%d].productId", i)

		p, found := s.products.FindByID(it.ProductID)
		if !found {
			return quote.Quote{}, &quote.Error{
				Code:    quote.CodeUnknownProduct,
				Message: fmt.Sprintf("Product %s not found", it.ProductID),
				Details: []quote.Detail{{Field: field, Issue: "not found"}},
			}
		}

		if !p.Available {
			return quote.Quote{}, &quote.Error{
				Code:    quote.CodeUnavailable,
				Message: fmt.Sprintf("Product %s is not available", it.ProductID),
				Details: []quote.Detail{{Field: field, Issue: "not available"}},
			}
		}

		lineTotal := p.UnitPriceCents * it.Quantity
		subtotal += lineTotal

		lines = append(lines, quote.Line{
			ProductID:      p.ProductID,
			Name:           p.Name,
			Quantity:       it.Quantity,
			UnitPriceCents: p.UnitPriceCents,
			LineTotalCents: lineTotal,
		})
	}

	discount, err := quote.ApplyCoupon(req.CouponCode, subtotal)
	if err != nil {
		return quote.Quote{}, err
	}

	base := subtotal - discount
	tax := quote.Tax(base)
	shipping := quote.Shipping(base)

	return quote.Quote{
		QuoteID:       quoteID,
		CustomerEmail: req.CustomerEmail,
		Currency:      quote.Currency,
		Lines:         lines,
		SubtotalCents: subtotal,
		DiscountCents: discount,
		TaxCents:      tax,
		ShippingCents: shipping,
		TotalCents:    base + tax + shipping,
		CreatedAt:     now,
	}, nil
}

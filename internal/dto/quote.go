package dto

import "time"

type QuoteRequest struct {
	CustomerEmail string             `json:"customer_email"`
	Items         []QuoteItemRequest `json:"items"`
	CouponCode    string             `json:"coupon_code"`
}

type QuoteItemRequest struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type QuoteResponse struct {
	QuoteID       string              `json:"quote_id"`
	CustomerEmail string              `json:"customer_email"`
	Currency      string              `json:"currency"`
	Items         []QuoteLineResponse `json:"items"`
	SubtotalCents int                 `json:"subtotal_cents"`
	DiscountCents int                 `json:"discount_cents"`
	TaxCents      int                 `json:"tax_cents"`
	ShippingCents int                 `json:"shipping_cents"`
	TotalCents    int                 `json:"total_cents"`
	CeatedAt      time.Time           `json:"created_at"`
}

type QuoteLineResponse struct {
	ProductID      string `json:"product_id"`
	Name           string `json:"name"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int    `json:"unit_price_cents"`
	LineTotalCents int    `json:"line_total_cents"`
}

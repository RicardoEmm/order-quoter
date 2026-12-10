package quote

import (
	"time"

	"github.com/RicardoEmm/order-quoter/internal/domain/catalog"
)

type ProductFinder interface {
	FindByID(id string) (catalog.Product, bool)
}

type Item struct {
	ProductID string
	Quantity  int
}

type Request struct {
	CustomerEmail string
	Items         []Item
	CouponCode    string
}

type Line struct {
	ProductID      string
	Name           string
	Quantity       int
	UnitPriceCents int
	LineTotalCents int
}

type Quote struct {
	QuoteID       string
	CustomerEmail string
	Currency      string
	Lines         []Line
	SubtotalCents int
	DiscountCents int
	TaxCents      int
	ShippingCents int
	TotalCents    int
	CreatedAt     time.Time
}

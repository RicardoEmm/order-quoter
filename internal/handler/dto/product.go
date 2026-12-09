package dto

type Product struct {
	ProductID      string `json:"product_id"`
	Name           string `json:"name"`
	Category       string `json:"category"`
	UnitPriceCents int    `json:"unit_price_cents"`
	Available      bool   `json:"available"`
}

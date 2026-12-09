package catalog

type Catalog struct {
	products []Product
}

func New() *Catalog {
	return &Catalog{
		products: []Product{
			{ProductID: "PROD-001", Name: "Teclado Mecanico", Category: "perifericos", UnitPriceCents: 129900, Available: true},
			{ProductID: "PROD-002", Name: "Mouse", Category: "perifericos", UnitPriceCents: 49900, Available: true},
			{ProductID: "PROD-003", Name: "Monitor 24 pulgadas", Category: "monitores", UnitPriceCents: 329900, Available: true},
			{ProductID: "PROD-004", Name: "Audifonos", Category: "audio", UnitPriceCents: 89900, Available: false},
		},
	}
}

func (c *Catalog) List(category string) []Product {
	result := []Product{}

	for _, p := range c.products {
		if category == "" || p.Category == category {
			result = append(result, p)
		}
	}
	return result
}

func (c *Catalog) FindByID(id string) (Product, bool) {
	for _, p := range c.products {
		if p.ProductID == id {
			return p, true
		}
	}

	return Product{}, false
}

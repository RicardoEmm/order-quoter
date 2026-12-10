package quote

import (
	"fmt"
	"net/mail"
)

const (
	maxItems    = 10
	minQuantity = 1
	maxQuantity = 20
)

func Validate(req Request) []Detail {
	var details []Detail

	addr, err := mail.ParseAddress(req.CustomerEmail)
	if err != nil || addr.Address != req.CustomerEmail {
		details = append(details, Detail{Field: "customerEmail", Issue: "invalid format"})
	}

	if len(req.Items) < 1 || len(req.Items) > maxItems {
		details = append(details, Detail{
			Field: "items",
			Issue: fmt.Sprintf("between 1 and %d elements", maxItems),
		})
	}

	seen := make(map[string]bool, len(req.Items))
	for i, it := range req.Items {
		field := fmt.Sprintf("items[%d]", i)

		if it.ProductID == "" {
			details = append(details, Detail{Field: field + ".productId", Issue: "is required"})
		} else if seen[it.ProductID] {
			details = append(details, Detail{Field: field + ".productId", Issue: "is repetead"})
		}
		seen[it.ProductID] = true

		if it.Quantity < minQuantity || it.Quantity > maxQuantity {
			details = append(details, Detail{
				Field: field + ".quantity",
				Issue: fmt.Sprintf("must be between %d and %d", minQuantity, maxQuantity),
			})
		}
	}

	return details
}

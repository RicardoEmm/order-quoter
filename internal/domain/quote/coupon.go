package quote

import (
	"fmt"
	"strings"
)

type coupon struct {
	percent          int
	minSubtotalCents int
}

var coupons = map[string]coupon{
	"BIENVENIDO10": {percent: 10},
	"MEGA20":       {percent: 20, minSubtotalCents: 500000},
}

func ApplyCoupon(code string, subtotal int) (int, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return 0, nil
	}

	c, ok := coupons[code]

	if !ok {
		return 0, &Error{
			Code:    CodeInvalidCoupon,
			Message: fmt.Sprintf("Coupon %s not exists", code),
			Details: []Detail{{Field: "couponCode", Issue: "not exists"}},
		}
	}

	if subtotal < c.minSubtotalCents {
		return 0, &Error{
			Code:    CodeCouponNotApplied,
			Message: fmt.Sprintf("Coupon %s requires a min subtotal of %d", code, c.minSubtotalCents),
			Details: []Detail{{Field: "couponCode", Issue: "min subtotal is not reach"}},
		}
	}

	return PercentOf(subtotal, c.percent), nil
}

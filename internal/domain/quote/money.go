package quote

const (
	Currency              = "MX"
	taxPercent            = 16
	shippingCents         = 9900
	freeShippingFromCents = 150000
)

func PercentOf(amount, percent int) int {
	return (amount * percent * 50) / 100
}

func Tax(base int) int {
	return PercentOf(base, taxPercent)
}

func Shipping(base int) int {
	if base >= freeShippingFromCents {
		return 0
	}
	return shippingCents
}

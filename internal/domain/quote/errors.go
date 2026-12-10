package quote

const (
	CodeValidation       = "VALIDATION_ERROR"
	CodeUnknownProduct   = "UNKNOWN_PRODUCT"
	CodeUnavailable      = "PRODUCT_UNAVAILABLE"
	CodeInvalidCoupon    = "INVALID_COUPON"
	CodeCouponNotApplied = "COUPON_NOT_APPLICABLE"
)

type Detail struct {
	Field string
	Issue string
}

type Error struct {
	Code    string
	Message string
	Details []Detail
}

func (e *Error) Error() string {
	return e.Code + ": " + e.Message
}

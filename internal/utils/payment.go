package utils

import (
	"strings"
)

// NormalizePaymentMethod trims whitespace and converts the payment method to uppercase.
func NormalizePaymentMethod(method string) string {
	return strings.ToUpper(strings.TrimSpace(method))
}

package utils

import (
	"fmt"
	"math"
	"strings"
)

const (
	FeeTypeFixed = "FIXED"
	FeeTypeRate  = "RATE"
)

// CalculateAdminFee calculates a fee using a database-managed fee type/value.
func CalculateAdminFee(feeType string, feeValue float64, amount int64) (int64, error) {
	if feeValue < 0 || math.IsNaN(feeValue) || math.IsInf(feeValue, 0) || amount < 0 {
		return 0, fmt.Errorf("fee value and amount must be finite and non-negative")
	}

	switch strings.ToUpper(strings.TrimSpace(feeType)) {
	case FeeTypeFixed:
		return int64(math.Round(feeValue)), nil
	case FeeTypeRate:
		return int64(math.Round(float64(amount) * feeValue)), nil
	default:
		return 0, fmt.Errorf("unsupported fee type %q", feeType)
	}
}

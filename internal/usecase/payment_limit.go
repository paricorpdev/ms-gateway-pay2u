package usecase

import (
	"fmt"

	"paygate/internal/entity"
	"paygate/internal/exception"
	"paygate/internal/utils"
)

func validateConfiguredAmountRange(amount, minAmount int64, maxAmount *int64) *exception.AppError {
	if amount < minAmount {
		return exception.Validation("amount is below configured minimum").WithDetails([]exception.FieldError{{
			Field:   "amount",
			Rule:    "min_amount",
			Param:   fmt.Sprintf("%d", minAmount),
			Message: fmt.Sprintf("amount must be at least %d", minAmount),
		}})
	}

	if maxAmount != nil && amount > *maxAmount {
		return exception.Validation("amount exceeds configured maximum").WithDetails([]exception.FieldError{{
			Field:   "amount",
			Rule:    "max_amount",
			Param:   fmt.Sprintf("%d", *maxAmount),
			Message: fmt.Sprintf("amount must not exceed %d", *maxAmount),
		}})
	}

	return nil
}

func calculatePaymentAmounts(method *entity.PaymentMethodMaster, amount, discount int64) (int64, int64, error) {
	if limitErr := validateConfiguredAmountRange(amount, method.MinAmount, method.MaxAmount); limitErr != nil {
		return 0, 0, limitErr
	}

	adminFee, err := utils.CalculateAdminFee(method.FeeType, method.FeeValue, amount)
	if err != nil {
		return 0, 0, exception.Internal(fmt.Errorf("calculate payment fee: %w", err))
	}

	amountTotal := amount + adminFee - discount
	if amountTotal < 0 {
		amountTotal = 0
	}
	return adminFee, amountTotal, nil
}

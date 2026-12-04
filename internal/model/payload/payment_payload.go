package payload

import (
	"math"
	"time"

	"paygate/internal/config"
	"paygate/internal/exception"
	"paygate/internal/utils"

	"github.com/go-playground/validator/v10"
)

var payloadValidator = config.NewValidator()

// CreatePaymentRequest is the incoming request from internal services.
type CreatePaymentRequest struct {
	MerchantReff      string           `json:"merchant_reff" validate:"required,max=255"`
	PaymentMethod     string           `json:"payment_method" validate:"required,max=50"`
	BillTitle         string           `json:"bill_title" validate:"required,max=255"`
	BillDescription   string           `json:"bill_description" validate:"omitempty,max=1000"`
	CustomerName      string           `json:"customer_name" validate:"required,max=255"`
	CustomerPhone     string           `json:"customer_phone" validate:"required,max=50"`
	CustomerEmail     string           `json:"customer_email" validate:"omitempty,email,max=255"`
	Amount            int64            `json:"amount" validate:"required,gte=1"`
	AmountPlatformFee int64            `json:"amount_platform_fee,omitempty" validate:"omitempty,gte=0"`
	AmountBundlingFee int64            `json:"amount_bundling_fee,omitempty" validate:"omitempty,gte=0"`
	BundlingDetails   []BundlingDetail `json:"bundling_details,omitempty" validate:"omitempty,dive"`
	AmountDiscount    int64            `json:"amount_discount,omitempty" validate:"omitempty,gte=0"`
	ExpiredMinutes    int              `json:"expired_minutes" validate:"gte=0"`
	RedirectURL       string           `json:"redirect_url" validate:"omitempty,url"`
}

type PaymentQuoteRequest struct {
	PaymentMethod     string           `json:"payment_method" validate:"required,max=50"`
	Amount            int64            `json:"amount" validate:"required,gte=1"`
	AmountPlatformFee int64            `json:"amount_platform_fee,omitempty" validate:"omitempty,gte=0"`
	AmountBundlingFee int64            `json:"amount_bundling_fee,omitempty" validate:"omitempty,gte=0"`
	BundlingDetails   []BundlingDetail `json:"bundling_details,omitempty" validate:"omitempty,dive"`
	AmountDiscount    int64            `json:"amount_discount,omitempty" validate:"omitempty,gte=0"`
}

type BundlingDetail struct {
	Type   string `json:"type" validate:"required,max=50"`
	Amount int64  `json:"amount" validate:"gte=0"`
}

func validateBundlingAmount(amount int64, details []BundlingDetail) error {
	if len(details) == 0 && amount == 0 {
		return nil
	}

	var detailTotal int64
	for _, detail := range details {
		if detail.Amount > math.MaxInt64-detailTotal {
			return exception.Validation("bundling detail amounts exceed the supported range").WithDetails([]exception.FieldError{{
				Field:   "bundling_details",
				Rule:    "sum_within_range",
				Message: "sum of bundling detail amounts must fit in BIGINT",
			}})
		}
		detailTotal += detail.Amount
	}

	if detailTotal != amount {
		return exception.Validation("amount_bundling_fee must equal the sum of bundling_details amounts").WithDetails([]exception.FieldError{{
			Field:   "amount_bundling_fee",
			Rule:    "sum_matches_bundling_details",
			Message: "amount_bundling_fee must equal the sum of bundling_details amounts",
		}})
	}
	return nil
}

func (r *PaymentQuoteRequest) Validate(v ...*validator.Validate) error {
	val := payloadValidator
	if len(v) > 0 && v[0] != nil {
		val = v[0]
	}

	r.PaymentMethod = utils.NormalizePaymentMethod(r.PaymentMethod)
	if err := val.Struct(r); err != nil {
		return exception.FromValidation(err)
	}
	if err := validateBundlingAmount(r.AmountBundlingFee, r.BundlingDetails); err != nil {
		return err
	}
	return nil
}

type PaymentQuoteResponse struct {
	PaymentMethod       string           `json:"payment_method"`
	Amount              int64            `json:"amount"`
	AmountAdminProvider int64            `json:"amount_admin_provider"`
	AmountPlatformFee   int64            `json:"amount_platform_fee"`
	AmountBundlingFee   int64            `json:"amount_bundling_fee"`
	BundlingDetails     []BundlingDetail `json:"bundling_details"`
	AmountDiscount      int64            `json:"amount_discount"`
	AmountTotal         int64            `json:"amount_total"`
	Currency            string           `json:"currency"`
}

// Validate validates the request fields using struct tags.
func (r *CreatePaymentRequest) Validate(v ...*validator.Validate) error {
	val := payloadValidator
	if len(v) > 0 && v[0] != nil {
		val = v[0]
	}

	r.PaymentMethod = utils.NormalizePaymentMethod(r.PaymentMethod)

	if err := val.Struct(r); err != nil {
		return exception.FromValidation(err)
	}
	if err := validateBundlingAmount(r.AmountBundlingFee, r.BundlingDetails); err != nil {
		return err
	}

	return nil
}

// PaymentResponse is returned after creating or querying a payment.
type PaymentResponse struct {
	ID                  string           `json:"id"`
	Provider            string           `json:"provider"`
	MerchantReff        string           `json:"merchant_reff"`
	Status              string           `json:"status"`
	PaymentMethod       string           `json:"payment_method"`
	PaymentCode         string           `json:"payment_code,omitempty"`
	Amount              int64            `json:"amount"`
	AmountAdminProvider int64            `json:"amount_admin_provider"`
	AmountPlatformFee   int64            `json:"amount_platform_fee"`
	AmountBundlingFee   int64            `json:"amount_bundling_fee"`
	BundlingDetails     []BundlingDetail `json:"bundling_details"`
	AmountDiscount      int64            `json:"amount_discount"`
	AmountTotal         int64            `json:"amount_total"`
	Currency            string           `json:"currency"`
	CustomerName        string           `json:"customer_name,omitempty"`
	PaymentReff         string           `json:"payment_reff,omitempty"`
	ExpiredAt           *time.Time       `json:"expired_at,omitempty"`
	PaidAt              *time.Time       `json:"paid_at,omitempty"`
	CreatedAt           time.Time        `json:"created_at"`
}

type PaymentMethodFee struct {
	Type  string  `json:"type"`
	Value float64 `json:"value"`
}

type PaymentMethodOption struct {
	Code      string           `json:"code"`
	Fee       PaymentMethodFee `json:"fee"`
	MinAmount int64            `json:"min_amount"`
	MaxAmount *int64           `json:"max_amount"`
}

// CallbackPayload is what Pay2U POSTs to our webhook endpoint.
type CallbackPayload struct {
	Token             string  `json:"token"`
	MerchantReff      string  `json:"merchant_reff"`
	PaymentMethodCode string  `json:"payment_method_code"`
	PaymentCode       string  `json:"payment_code"`
	PaymentReff       string  `json:"payment_reff"`
	PaymentDate       string  `json:"payment_date"`
	BillTitle         string  `json:"bill_title"`
	BillCustomerName  string  `json:"bill_customer_name"`
	BillCurrency      string  `json:"bill_currency"`
	Amount            float64 `json:"amount"`
	AmountAdmin       float64 `json:"amount_admin"`
	AmountDiscount    float64 `json:"amount_discount"`
	AmountTotal       float64 `json:"amount_total"`
	AmountPaid        float64 `json:"amount_paid"`
	Status            int     `json:"status"` // 1=Paid, 2=Process, 3=Refund
}

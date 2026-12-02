package payload

import (
	"paygate/internal/config"
	"paygate/internal/exception"

	"github.com/go-playground/validator/v10"
)

var disbursementValidator = config.NewValidator()

type AccountNameInquiryRequest struct {
	ReceiverAccountNumber string `json:"receiver_account_number" validate:"required,max=255"`
	ReceiverBank          string `json:"receiver_bank" validate:"required,max=50"`
}

func (r *AccountNameInquiryRequest) Validate(v ...*validator.Validate) error {
	validate := disbursementValidator
	if len(v) > 0 && v[0] != nil {
		validate = v[0]
	}
	if err := validate.Struct(r); err != nil {
		return exception.FromValidation(err)
	}
	return nil
}

type AccountNameInquiryResponse struct {
	ReceiverAccountNumber string `json:"receiver_account_number"`
	ReceiverName          string `json:"receiver_name"`
	ReceiverBank          string `json:"receiver_bank"`
	ReceiverBankName      string `json:"receiver_bank_name,omitempty"`
}

// DisbursementInquiryRequest follows Pay2U's account-inquiry fields and adds
// transaction_id to link the payout to the successful incoming payment.
type DisbursementInquiryRequest struct {
	TransactionID string `json:"transaction_id" validate:"required,uuid4"`
	MerchantReff  string `json:"merchant_reff" validate:"required,max=255"`
	ChannelCode   string `json:"channel_code" validate:"omitempty,max=50"`
	// URLListenerMerchant is accepted for backward compatibility but ignored.
	// Pay2U's callback listener is configured by the gateway, not by API callers.
	URLListenerMerchant string `json:"url_listener_merchant,omitempty"`
	ReceiverAccount     string `json:"receiver_account_number" validate:"required,max=255"`
	ReceiverName        string `json:"receiver_name" validate:"required,max=255"`
	ReceiverBank        string `json:"receiver_bank" validate:"required,max=50"`
	Amount              int64  `json:"amount" validate:"required,gt=0"`
	AmountAdmin         int64  `json:"amount_admin,omitempty" validate:"omitempty,gte=0"`
	AmountDiscount      int64  `json:"amount_discount" validate:"gte=0"`
	AmountTotal         int64  `json:"amount_total,omitempty" validate:"omitempty,gte=0"`
	Note                string `json:"note" validate:"omitempty,max=1000"`
	ExpiredMinutes      int    `json:"expired_minutes" validate:"gte=0,lte=1440"`
	URLRedirectMerchant string `json:"url_redirect_merchant" validate:"omitempty,url,max=2048"`
}

func (r *DisbursementInquiryRequest) Validate(v ...*validator.Validate) error {
	validate := disbursementValidator
	if len(v) > 0 && v[0] != nil {
		validate = v[0]
	}
	if err := validate.Struct(r); err != nil {
		return exception.FromValidation(err)
	}
	return nil
}

type DisbursementResponse struct {
	ID                      string `json:"id"`
	TransactionID           string `json:"transaction_id"`
	MerchantReff            string `json:"merchant_reff"`
	ChannelCode             string `json:"channel_code"`
	URLListenerMerchant     string `json:"url_listener_merchant"`
	ExpiredMinutes          int    `json:"expired_minutes"`
	Amount                  int64  `json:"amount"`
	AmountAdmin             int64  `json:"amount_admin"`
	AmountDiscount          int64  `json:"amount_discount"`
	AmountTotal             int64  `json:"amount_total"`
	Currency                string `json:"currency"`
	BeneficiaryAccount      string `json:"receiver_account_number"`
	BeneficiaryName         string `json:"receiver_name"`
	BeneficiaryBankCode     string `json:"receiver_bank"`
	BeneficiaryBankName     string `json:"receiver_bank_name,omitempty"`
	Status                  string `json:"status"`
	Message                 string `json:"message,omitempty"`
	ProviderDisbursementRef string `json:"provider_reference_no,omitempty"`
	TransferDate            string `json:"transfer_date,omitempty"`
	Note                    string `json:"note,omitempty"`
}

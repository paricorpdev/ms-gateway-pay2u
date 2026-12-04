package converter

import (
	"encoding/json"

	"paygate/internal/entity"
	"paygate/internal/model/payload"
)

// ToPaymentResponse maps a transaction entity onto its API representation.
func ToPaymentResponse(tx *entity.Transaction) *payload.PaymentResponse {
	var bundlingDetails []payload.BundlingDetail
	if len(tx.BundlingDetails) > 0 {
		_ = json.Unmarshal(tx.BundlingDetails, &bundlingDetails)
	}
	if bundlingDetails == nil {
		bundlingDetails = []payload.BundlingDetail{}
	}

	return &payload.PaymentResponse{
		ID:                  tx.ID.String(),
		Provider:            tx.Provider,
		MerchantReff:        tx.MerchantReff,
		Status:              tx.Status,
		PaymentMethod:       tx.PaymentMethod,
		PaymentCode:         tx.PaymentCode,
		Amount:              tx.Amount,
		AmountAdminProvider: tx.AmountAdminProvider,
		AmountPlatformFee:   tx.AmountPlatformFee,
		AmountBundlingFee:   tx.AmountBundlingFee,
		BundlingDetails:     bundlingDetails,
		AmountDiscount:      tx.AmountDiscount,
		AmountTotal:         tx.AmountTotal,
		Currency:            tx.Currency,
		CustomerName:        tx.CustomerName,
		PaymentReff:         tx.PaymentReff,
		ExpiredAt:           tx.ExpiredAt,
		PaidAt:              tx.PaidAt,
		CreatedAt:           tx.CreatedAt,
	}
}

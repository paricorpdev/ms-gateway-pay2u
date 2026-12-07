package pay2u

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"paygate/internal/provider"
)

type Provider struct {
	client *Client
}

func NewProvider(client *Client) *Provider {
	return &Provider{
		client: client,
	}
}

func (p *Provider) Name() string {
	return "pay2u"
}

func (p *Provider) resolveListenerURL(reqCallbackURL string) string {
	if p.client != nil && p.client.config.CallbackBaseURL != "" {
		return fmt.Sprintf("%s/api/v1/providers/pay2u/payments/callback", strings.TrimRight(p.client.config.CallbackBaseURL, "/"))
	}
	return reqCallbackURL
}

func (p *Provider) CreateBill(ctx context.Context, req *provider.BillRequest) (*provider.BillResult, error) {
	if req.ProviderMethodCode == "" {
		return nil, fmt.Errorf("provider method code is required")
	}
	billingURL := p.getBillingURL(req.PaymentMethodType)
	if billingURL == "" {
		return nil, fmt.Errorf("unsupported payment method type %q", req.PaymentMethodType)
	}

	submitReq := &SubmitBillRequest{
		MerchantReff:        req.MerchantReff,
		PaymentMethodCode:   req.ProviderMethodCode,
		URLListenerMerchant: p.resolveListenerURL(req.CallbackURL),
		URLRedirectMerchant: req.RedirectURL,
		BillTitle:           req.BillTitle,
		BillDescription:     req.BillDescription,
		BillCustomerName:    req.CustomerName,
		BillCustomerPhone:   req.CustomerPhone,
		BillCustomerEmail:   req.CustomerEmail,
		BillCurrency:        req.Currency,
		Amount:              req.Amount,
		AmountAdmin:         req.AmountAdmin,
		AmountDiscount:      req.AmountDiscount,
		AmountTotal:         req.AmountTotal,
		ExpiredMinutes:      req.ExpiredMinutes,
	}

	res, err := p.client.SubmitBill(ctx, billingURL, submitReq)
	if err != nil {
		return nil, err
	}

	return &provider.BillResult{
		Token:             res.Token,
		MerchantReff:      res.MerchantReff,
		PaymentMethodCode: req.ProviderMethodCode,
		PaymentCode:       res.PaymentCode,
		AmountTotal:       int64(res.AmountTotal),
		ExpiredMinutes:    res.ExpiredMinutes,
		Status:            res.Status,
	}, nil
}

func (p *Provider) GetBill(ctx context.Context, token, methodCode string) (*provider.BillResult, error) {
	if methodCode == "" {
		return nil, fmt.Errorf("provider method code is required")
	}
	res, err := p.client.GetBill(ctx, token, methodCode)
	if err != nil {
		return nil, err
	}

	status := res.Status
	var paymentReff string
	var paymentDate string

	for _, payment := range res.Payments {
		if payment.Status == 1 {
			status = 1
			paymentReff = payment.PaymentReff
			paymentDate = payment.PaymentDate
			break
		}
	}

	if status == 0 && len(res.Payments) > 0 {
		latest := res.Payments[len(res.Payments)-1]
		status = latest.Status
		paymentReff = latest.PaymentReff
		paymentDate = latest.PaymentDate
	}

	return &provider.BillResult{
		Token:             res.Token,
		MerchantReff:      res.MerchantReff,
		PaymentMethodCode: res.PaymentMethodCode,
		PaymentCode:       res.PaymentCode,
		AmountTotal:       int64(res.AmountTotal),
		ExpiredMinutes:    res.ExpiredMinutes,
		Status:            status,
		PaymentReff:       paymentReff,
		PaymentDate:       paymentDate,
	}, nil
}

func (p *Provider) ParseCallback(payload []byte) (*provider.CallbackResult, error) {
	var cb struct {
		Token             string  `json:"token"`
		MerchantReff      string  `json:"merchant_reff"`
		PaymentMethodCode string  `json:"payment_method_code"`
		PaymentCode       string  `json:"payment_code"`
		PaymentReff       string  `json:"payment_reff"`
		PaymentDate       string  `json:"payment_date"`
		AmountPaid        float64 `json:"amount_paid"`
		Status            int     `json:"status"`
	}

	if err := json.Unmarshal(payload, &cb); err != nil {
		return nil, fmt.Errorf("unmarshal callback payload: %w", err)
	}

	return &provider.CallbackResult{
		MerchantReff:  cb.MerchantReff,
		ProviderToken: cb.Token,
		PaymentReff:   cb.PaymentReff,
		PaymentDate:   cb.PaymentDate,
		AmountPaid:    int64(cb.AmountPaid),
		Status:        cb.Status,
	}, nil
}

func (p *Provider) getBillingURL(paymentMethodCode string) string {
	switch strings.ToUpper(strings.TrimSpace(paymentMethodCode)) {
	case "QRIS":
		return p.client.config.BaseURL + p.client.config.BillingQRISURL
	case "CC":
		return p.client.config.BaseURL + p.client.config.BillingCCURL
	case "VA":
		return p.client.config.BaseURL + p.client.config.BillingVAURL
	default:
		return ""
	}
}

var _ provider.PaymentProvider = (*Provider)(nil)

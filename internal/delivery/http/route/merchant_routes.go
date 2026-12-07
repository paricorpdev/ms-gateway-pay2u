package route

import "github.com/gofiber/fiber/v2"

// Merchant routes are the provider-neutral APIs authenticated with X-API-Key.
func (c *RouteConfig) setupMerchantRoutes() {
	api := c.App.Group(apiV1Prefix)
	if c.PaymentController != nil {
		var authHandlers []fiber.Handler
		if c.APIKeyMiddleware != nil {
			authHandlers = append(authHandlers, c.APIKeyMiddleware)
		}
		payments := api.Group("/payments", authHandlers...)
		payments.Get("/methods", c.PaymentController.ListPaymentMethods)
		payments.Post("/quote", c.PaymentController.QuotePayment)
		payments.Post("/", c.PaymentController.CreatePayment)
		payments.Get("/:merchant_reff", c.PaymentController.GetPayment)
		payments.Post("/:merchant_reff/refresh", c.PaymentController.RefreshPayment)
	}

	if c.DisbursementController != nil {
		var authHandlers []fiber.Handler
		if c.APIKeyMiddleware != nil {
			authHandlers = append(authHandlers, c.APIKeyMiddleware)
		}
		disbursements := api.Group("/disbursements", authHandlers...)
		disbursements.Post("/account-inquiry", c.DisbursementController.InquiryRecipientAccount)
		disbursements.Post("/transfer", c.DisbursementController.SubmitTransfer)
		disbursements.Get("/:merchant_reff", c.DisbursementController.GetDisbursement)
	}
}

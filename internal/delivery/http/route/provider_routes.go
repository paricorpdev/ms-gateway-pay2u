package route

// Provider routes are registered by provider module. Compatibility callbacks
// stay here until all providers and clients have moved to the namespaced paths.
func (c *RouteConfig) setupProviderRoutes() {
	c.setupPay2URoutes()
	c.setupLegacyProviderCallbackRoutes()
}

func (c *RouteConfig) setupPay2URoutes() {
	pay2u := c.App.Group(apiV1Prefix + "/providers/pay2u")
	if c.PaymentController != nil {
		pay2u.Post("/payments/callback", c.PaymentController.CallbackHandler("pay2u"))
	}
	if c.DisbursementController != nil {
		pay2u.Post("/disbursements/callback", c.DisbursementController.CallbackHandler("pay2u"))
	}
}

func (c *RouteConfig) setupLegacyProviderCallbackRoutes() {
	api := c.App.Group(apiV1Prefix)

	if c.PaymentController != nil {
		api.Post("/payments/callback/:provider", c.PaymentController.HandleCallback)
	}
	if c.DisbursementController != nil {
		api.Post("/disbursements/callback/:provider", c.DisbursementController.HandleCallback)
	}
}

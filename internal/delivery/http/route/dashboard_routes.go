package route

import "paygate/internal/delivery/http/middleware"

// Dashboard routes use the dashboard user's key and stay separate from the
// merchant-facing API routes and provider callback routes.
func (c *RouteConfig) setupDashboardRoutes() {
	if c.MerchantController == nil && c.DisbursementController == nil {
		return
	}

	dashboard := c.App.Group(apiV1Prefix+"/admin", c.DashboardUserKeyMiddleware)
	if c.MerchantController != nil {
		merchants := dashboard.Group("/merchants")
		merchants.Post("/", middleware.RequireDashboardAdmin(), c.MerchantController.CreateMerchant)
		merchants.Get("/", c.MerchantController.ListMerchants)
		merchants.Get("/:uuid", c.MerchantController.GetMerchant)
		merchants.Put("/:uuid", middleware.RequireDashboardAdmin(), c.MerchantController.UpdateMerchant)
		merchants.Post("/:uuid/rotate-key", middleware.RequireDashboardAdmin(), c.MerchantController.RotateAPIKey)
		merchants.Post("/:uuid/rotate-webhook-secret", middleware.RequireDashboardAdmin(), c.MerchantController.RotateWebhookSecret)
	}
	if c.DisbursementController != nil {
		disbursements := dashboard.Group("/disbursements")
		disbursements.Get("/", c.DisbursementController.ListAdmin)
		disbursements.Get("/:id", c.DisbursementController.GetAdmin)
	}
}

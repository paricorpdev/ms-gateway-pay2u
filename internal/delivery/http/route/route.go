package route

import (
	"strings"

	"paygate/internal/audit"
	"paygate/internal/config"
	"paygate/internal/delivery/http/controller"
	"paygate/internal/delivery/http/middleware"
	"paygate/internal/exception"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/sirupsen/logrus"
)

type RouteConfig struct {
	App    *fiber.App
	Config *config.Config
	Log    *logrus.Logger

	APIKeyMiddleware           fiber.Handler
	DashboardUserKeyMiddleware fiber.Handler
	AuditWorker                *audit.AuditWorker

	PaymentController      *controller.PaymentController
	DisbursementController *controller.DisbursementController
	MerchantController     *controller.MerchantController
	HealthController       *controller.HealthController
}

const apiV1Prefix = "/api/v1"

func (c *RouteConfig) Setup() {
	c.setupMiddleware()
	c.setupSystemRoutes()
	c.setupProviderRoutes()
	c.setupMerchantRoutes()
	c.setupDashboardRoutes()
	c.setupFallback()
}

func (c *RouteConfig) setupMiddleware() {
	c.App.Use(recover.New(recover.Config{EnableStackTrace: !c.Config.App.IsProduction()}))

	c.App.Use(middleware.NewRequestID(c.Log))

	c.App.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Join(c.Config.Web.CORS.AllowOrigins, ","),
		AllowMethods:     strings.Join(c.Config.Web.CORS.AllowMethods, ","),
		AllowHeaders:     strings.Join(c.Config.Web.CORS.AllowHeaders, ","),
		ExposeHeaders:    strings.Join(c.Config.Web.CORS.ExposeHeaders, ","),
		AllowCredentials: c.Config.Web.CORS.AllowCredentials,
		MaxAge:           c.Config.Web.CORS.MaxAge,
	}))

	c.App.Use(helmet.New(helmet.Config{
		XSSProtection:             "0",
		ContentTypeNosniff:        "nosniff",
		XFrameOptions:             "DENY",
		ReferrerPolicy:            "no-referrer",
		CrossOriginEmbedderPolicy: "require-corp",
		CrossOriginOpenerPolicy:   "same-origin",
	}))

	c.App.Use(compress.New(compress.Config{Level: compress.LevelDefault}))

	if c.AuditWorker != nil {
		c.App.Use(middleware.NewAuditMiddleware(c.AuditWorker))
	}

	c.App.Use(middleware.NewAccessLog())

	if c.Config.Web.RateLimit.Enabled {
		c.App.Use(limiter.New(limiter.Config{
			Max:        c.Config.Web.RateLimit.Max,
			Expiration: c.Config.Web.RateLimit.Expiration,
			Next: func(ctx *fiber.Ctx) bool {
				return strings.HasPrefix(ctx.Path(), "/health")
			},
			LimitReached: rateLimitReached,
		}))
	}

	c.App.Use(middleware.NewTimeout(c.Config.Web.RequestTimeout))
}

func (c *RouteConfig) setupFallback() {
	c.App.Use(func(ctx *fiber.Ctx) error {
		return exception.NotFound("route " + ctx.Method() + " " + ctx.Path() + " does not exist")
	})
}

func rateLimitReached(*fiber.Ctx) error {
	return exception.New(exception.CodeRateLimited, fiber.StatusTooManyRequests,
		"too many requests, please retry later")
}

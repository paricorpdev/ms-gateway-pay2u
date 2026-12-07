package route

import (
	"github.com/gofiber/fiber/v2/middleware/monitor"
	"github.com/gofiber/swagger"
)

func (c *RouteConfig) setupSystemRoutes() {
	health := c.App.Group("/health")
	health.Get("/live", c.HealthController.Live)
	health.Get("/ready", c.HealthController.Ready)
	c.App.Get("/", c.HealthController.Live)

	if c.Config.Web.Metrics.Enabled {
		c.App.Get(c.Config.Web.Metrics.Path, monitor.New(monitor.Config{Title: c.Config.App.Name}))
	}

	api := c.App.Group(apiV1Prefix)
	api.Get("/docs/*", swagger.HandlerDefault)
}

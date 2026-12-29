// Package server configures the Gin HTTP router, middleware, and embedded SPA serving.
package server

import (
	"io/fs"
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/jaedentyy/cloudfolio/backend/internal/config"
	"github.com/jaedentyy/cloudfolio/backend/internal/handler"
)

// Dependencies groups HTTP handlers and static assets needed to construct the router.
type Dependencies struct {
	Config        config.Config
	Logger        *slog.Logger
	HealthHandler *handler.HealthHandler
	Portfolio     handler.PortfolioHandler
	FrontendFS    fs.FS
}

// NewRouter constructs the Gin engine with middleware, API routes, and embedded SPA serving.
func NewRouter(deps Dependencies) (*gin.Engine, error) {
	switch deps.Config.AppEnv {
	case "production":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}

	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, err
	}

	router.Use(gin.Recovery())
	router.Use(SecurityHeaders())
	router.Use(RequestLogger(logger))

	// Health check endpoint used by AWS Application Load Balancer and local smoke checks.
	router.GET("/healthz", deps.HealthHandler.Check)

	api := router.Group("/api/v1")
	api.GET("/public/:slug", deps.Portfolio.Public)
	owner := api.Group("/portfolio")
	if deps.Config.FakeLogin {
		owner.Use(func(c *gin.Context) {
			if c.Request.Method != "GET" && (c.GetHeader("X-CSRF-Token") != "local-test" || c.GetHeader("Sec-Fetch-Site") == "cross-site") {
				c.AbortWithStatusJSON(403, gin.H{"code": "csrf_failed", "error": "Invalid local CSRF token."})
				return
			}
			c.Set("userId", "test-user")
		})
	}
	owner.GET("", deps.Portfolio.Owner)
	owner.PUT("", deps.Portfolio.Owner)
	owner.POST("/publish", deps.Portfolio.Owner)
	owner.POST("/unpublish", deps.Portfolio.Owner)
	owner.DELETE("", deps.Portfolio.Owner)

	// Same-origin embedded React SPA fallback.
	router.NoRoute(spaFallbackHandler(deps.FrontendFS))

	return router, nil
}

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

	// Versioned REST API group (domain endpoints will be mounted here in subsequent iterations).
	_ = router.Group("/api/v1")

	// Same-origin embedded React SPA fallback.
	router.NoRoute(spaFallbackHandler(deps.FrontendFS))

	return router, nil
}

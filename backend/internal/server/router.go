// Package server configures the Gin HTTP router, middleware, and embedded SPA serving.
package server

import (
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/jaedentyy/cloudfolio/backend/internal/config"
	"github.com/jaedentyy/cloudfolio/backend/internal/handler"
)

// Set by the release build so a stale binary cannot report the desired version.
var release = "local"

// Dependencies groups HTTP handlers and static assets needed to construct the router.
type Dependencies struct {
	Config        config.Config
	Logger        *slog.Logger
	HealthHandler *handler.HealthHandler
	Portfolio     handler.PortfolioHandler
	Accounts      handler.Accounts
	Images        handler.Images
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

	// Log the recovered status without dumping request headers or panic payloads.
	router.Use(RequestLogger(logger))
	router.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, _ any) {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": "internal_error", "error": "Request failed."})
	}))
	router.Use(SecurityHeaders())
	router.Use(func(c *gin.Context) { c.Header("X-Release", release) })
	if id := deps.Config.InstanceID; id != "" {
		router.Use(func(c *gin.Context) { c.Header("X-Served-By", id) })
	}

	// Health check endpoint used by AWS Application Load Balancer and local smoke checks.
	router.GET("/healthz", deps.HealthHandler.Check)

	guard := http.NewCrossOriginProtection()
	api := router.Group("/api/v1", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		if guard.Check(c.Request) != nil {
			c.AbortWithStatusJSON(403, gin.H{"code": "csrf_failed", "error": "Cross-origin request rejected."})
		}
	})
	accounts := deps.Accounts
	accounts.Fake = deps.Config.FakeLogin
	accounts.Secure = deps.Config.CookieSecure
	api.GET("/csrf", accounts.PreAuth)
	api.POST("/register", accounts.Credentials)
	api.POST("/login", accounts.Credentials)
	api.GET("/public/:slug", deps.Portfolio.Public)
	api.GET("/public/:slug/images/:id", deps.Images.Serve)
	auth := api.Group("", accounts.Require)
	auth.GET("/me", accounts.Session)
	auth.POST("/logout", accounts.Session)
	auth.POST("/logout-all", accounts.Session)
	auth.POST("/password", accounts.Password)
	auth.POST("/images", deps.Images.Serve)
	auth.GET("/images/:id", deps.Images.Serve)
	auth.DELETE("/images/:id", deps.Images.Serve)
	owner := auth.Group("/portfolio")
	owner.GET("", deps.Portfolio.Owner)
	owner.PUT("", deps.Portfolio.Owner)
	owner.POST("/publish", deps.Portfolio.Owner)
	owner.POST("/unpublish", deps.Portfolio.Owner)
	owner.DELETE("", deps.Portfolio.Owner)

	// Same-origin embedded React SPA fallback.
	router.NoRoute(spaFallbackHandler(deps.FrontendFS, deps.Config.AppEnv == "production"))

	return router, nil
}

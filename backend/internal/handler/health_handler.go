// Package handler implements HTTP transport handlers for the Gin router.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/jaedentyy/cloudfolio/backend/internal/service"
)

// HealthHandler handles HTTP requests for service health checks.
type HealthHandler struct {
	service service.HealthService
}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler(svc service.HealthService) *HealthHandler {
	return &HealthHandler{service: svc}
}

// Check handles GET /healthz.
func (h *HealthHandler) Check(c *gin.Context) {
	status, err := h.service.Check(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, status)
		return
	}

	c.JSON(http.StatusOK, status)
}

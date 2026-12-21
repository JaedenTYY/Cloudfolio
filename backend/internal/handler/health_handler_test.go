package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/jaedentyy/cloudfolio/backend/internal/service"
)

type stubHealthService struct {
	status service.HealthStatus
	err    error
}

func (s stubHealthService) Check(_ context.Context) (service.HealthStatus, error) {
	return s.status, s.err
}

func TestHealthHandlerCheckOK(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewHealthHandler(stubHealthService{
		status: service.HealthStatus{
			Status:      "ok",
			Service:     "cloudfolio",
			Environment: "test",
			Timestamp:   "2026-12-20T08:30:00Z",
		},
	})

	router := gin.New()
	router.GET("/healthz", h.Check)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body service.HealthStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}
	if body.Status != "ok" || body.Service != "cloudfolio" {
		t.Errorf("unexpected response body: %+v", body)
	}
}

func TestHealthHandlerCheckServiceUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewHealthHandler(stubHealthService{
		status: service.HealthStatus{
			Status:      "unhealthy",
			Service:     "cloudfolio",
			Environment: "test",
			Timestamp:   "2026-12-20T08:30:00Z",
		},
		err: errors.New("probe failed"),
	})

	router := gin.New()
	router.GET("/healthz", h.Check)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

// Package service implements CloudFolio's application and domain business logic.
package service

import (
	"context"
	"time"

	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
)

// ServiceName identifies the CloudFolio backend service in health responses.
const ServiceName = "cloudfolio"

// HealthStatus represents the application health payload returned by /healthz.
type HealthStatus struct {
	Status      string `json:"status"`
	Service     string `json:"service"`
	Environment string `json:"environment"`
	Timestamp   string `json:"timestamp"`
}

// HealthService coordinates health checks across application dependencies.
type HealthService interface {
	Check(ctx context.Context) (HealthStatus, error)
}

type healthService struct {
	repo        repository.HealthRepository
	environment string
	now         func() time.Time
}

// NewHealthService constructs a HealthService with the given repository and environment name.
func NewHealthService(repo repository.HealthRepository, environment string) HealthService {
	return &healthService{
		repo:        repo,
		environment: environment,
		now:         time.Now,
	}
}

// Check runs the repository ping and builds the health response payload.
func (s *healthService) Check(ctx context.Context) (HealthStatus, error) {
	status := HealthStatus{
		Status:      "ok",
		Service:     ServiceName,
		Environment: s.environment,
		Timestamp:   s.now().UTC().Format(time.RFC3339),
	}

	if err := s.repo.Ping(ctx); err != nil {
		status.Status = "unhealthy"
		return status, err
	}

	return status, nil
}

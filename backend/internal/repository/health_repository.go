// Package repository defines persistence and external dependency boundaries for CloudFolio.
package repository

import "context"

// HealthRepository defines the persistence/dependency check boundary for health probes.
// Future DynamoDB and S3 repositories will live in this package alongside this interface.
type HealthRepository interface {
	Ping(ctx context.Context) error
}

// SystemHealthRepository performs a lightweight stateless readiness check suitable
// for Application Load Balancer target health checks.
type SystemHealthRepository struct{}

// NewSystemHealthRepository creates a new SystemHealthRepository.
func NewSystemHealthRepository() *SystemHealthRepository {
	return &SystemHealthRepository{}
}

// Ping verifies that the process context is active and ready to serve requests.
func (r *SystemHealthRepository) Ping(ctx context.Context) error {
	return ctx.Err()
}

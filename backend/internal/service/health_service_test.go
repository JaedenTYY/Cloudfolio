package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

type stubHealthRepository struct {
	err error
}

func (s stubHealthRepository) Ping(_ context.Context) error {
	return s.err
}

func TestHealthServiceCheckHealthy(t *testing.T) {
	fixedTime := time.Date(2026, 12, 20, 8, 30, 0, 0, time.UTC)
	svc := &healthService{
		repo:        stubHealthRepository{},
		environment: "test",
		now:         func() time.Time { return fixedTime },
	}

	status, err := svc.Check(context.Background())
	if err != nil {
		t.Fatalf("Check() unexpected error: %v", err)
	}

	if status.Status != "ok" {
		t.Errorf("Status = %q, want %q", status.Status, "ok")
	}
	if status.Service != ServiceName {
		t.Errorf("Service = %q, want %q", status.Service, ServiceName)
	}
	if status.Environment != "test" {
		t.Errorf("Environment = %q, want %q", status.Environment, "test")
	}
	if status.Timestamp != "2026-12-20T08:30:00Z" {
		t.Errorf("Timestamp = %q, want %q", status.Timestamp, "2026-12-20T08:30:00Z")
	}
}

func TestHealthServiceCheckUnhealthy(t *testing.T) {
	expectedErr := errors.New("dependency unreachable")
	svc := NewHealthService(stubHealthRepository{err: expectedErr}, "production")

	status, err := svc.Check(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("Check() error = %v, want %v", err, expectedErr)
	}
	if status.Status != "unhealthy" {
		t.Errorf("Status = %q, want %q", status.Status, "unhealthy")
	}
}

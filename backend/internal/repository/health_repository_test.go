package repository

import (
	"context"
	"testing"
)

func TestSystemHealthRepositoryPing(t *testing.T) {
	repo := NewSystemHealthRepository()

	if err := repo.Ping(context.Background()); err != nil {
		t.Fatalf("Ping() with active context returned error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := repo.Ping(ctx); err == nil {
		t.Fatal("Ping() with canceled context expected error, got nil")
	}
}

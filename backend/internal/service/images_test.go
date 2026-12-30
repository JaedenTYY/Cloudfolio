package service

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
)

type uploadStub struct {
	ImageStore
	images  []repository.ImageInfo
	removed string
	saved   bool
}

func (s *uploadStub) Inventory(context.Context, string) ([]repository.ImageInfo, string, error) {
	return s.images, "generation", nil
}
func (*uploadStub) Draft(context.Context, string) (portfolio.Draft, error) {
	return portfolio.Draft{}, portfolio.ErrMissing
}
func (s *uploadStub) RemoveImage(_ context.Context, _, id string, _ portfolio.Version) error {
	s.removed = id
	return nil
}
func (s *uploadStub) SaveImage(_ context.Context, _, _, _ string, _ []byte, last string) error {
	s.saved = last == "generation"
	return nil
}

func TestImageQuotaAndAbandonedUpload(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	store := &uploadStub{images: make([]repository.ImageInfo, 256)}
	for i := range store.images {
		store.images[i] = repository.ImageInfo{ID: "recent", Created: time.Now().Unix()}
	}
	svc := Images{Store: store}
	if _, err := svc.Upload(t.Context(), "u", "image/png", b.Bytes()); err != ErrImageLimit || store.saved || store.removed != "" {
		t.Fatalf("expected quota rejection, got %v", err)
	}
	store.images[0] = repository.ImageInfo{ID: "abandoned", Created: time.Now().Add(-25 * time.Hour).Unix()}
	if _, err := svc.Upload(t.Context(), "u", "image/png", b.Bytes()); err != nil || !store.saved || store.removed != "abandoned" {
		t.Fatalf("expected expired upload to be reclaimed, got %v", err)
	}
	store.images[0] = repository.ImageInfo{ID: "interrupted", Created: time.Now().Unix(), Removing: true}
	if _, err := svc.Upload(t.Context(), "u", "image/png", b.Bytes()); err != nil || store.removed != "interrupted" {
		t.Fatalf("expected interrupted removal to be retried, got %v", err)
	}
}

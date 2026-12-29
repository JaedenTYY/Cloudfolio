package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
	_ "golang.org/x/image/webp" // Register WebP for image.DecodeConfig and image.Decode.
	"image"
	"image/jpeg"
	"image/png"
	"io"
)

// ImageStore separates object storage from media policy.
type ImageStore interface {
	Draft(context.Context, string) (portfolio.Draft, error)
	Snapshot(context.Context, string) (string, portfolio.Content, error)
	SaveImage(context.Context, string, string, string, []byte) error
	OpenImage(context.Context, string, string) (io.ReadCloser, string, error)
	RemoveImage(context.Context, string, string, portfolio.Version) error
}

// Images validates uploads and authorizes private and public reads.
type Images struct{ Store ImageStore }

var imageSlots = make(chan struct{}, 2)

// Upload validates the header before allocating a full pixel buffer.
func (s Images) Upload(ctx context.Context, user, mime string, data []byte) (string, error) {
	if mime != "image/jpeg" && mime != "image/png" && mime != "image/webp" {
		return "", portfolio.ErrMedia
	}
	select {
	case imageSlots <- struct{}{}:
		defer func() { <-imageSlots }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || mime != "image/"+format {
		return "", portfolio.ErrMedia
	}
	if cfg.Width > 4096 || cfg.Height > 4096 || cfg.Width*cfg.Height > 4000000 {
		return "", portfolio.ErrLarge
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", portfolio.ErrInvalid
	}
	var out bytes.Buffer
	if format == "jpeg" {
		err = jpeg.Encode(&out, img, &jpeg.Options{Quality: 88})
	} else {
		mime = "image/png"
		err = png.Encode(&out, img)
	}
	if err != nil {
		return "", portfolio.ErrInvalid
	}
	id := rand.Text()
	return id, s.Store.SaveImage(ctx, user, id, mime, out.Bytes())
}

func uses(p portfolio.Content, id string) bool {
	if p.Profile.ImageID != nil && *p.Profile.ImageID == id {
		return true
	}
	for _, pr := range p.Projects {
		if pr.ImageID != nil && *pr.ImageID == id {
			return true
		}
	}
	return false
}

// Open requires snapshot membership for anonymous reads.
func (s Images) Open(ctx context.Context, user, slug, id string) (io.ReadCloser, string, error) {
	if !imagePattern.MatchString(id) {
		return nil, "", portfolio.ErrMissing
	}
	if user == "" {
		if !validSlug(slug) {
			return nil, "", portfolio.ErrMissing
		}
		owner, p, err := s.Store.Snapshot(ctx, slug)
		if err != nil {
			return nil, "", err
		}
		if owner == "" || !uses(p, id) {
			return nil, "", portfolio.ErrMissing
		}
		user = owner
	}
	return s.Store.OpenImage(ctx, user, id)
}

// Remove preserves images referenced by either copy.
func (s Images) Remove(ctx context.Context, user, id string) error {
	if !imagePattern.MatchString(id) {
		return portfolio.ErrMissing
	}
	d, err := s.Store.Draft(ctx, user)
	if err != nil && !errors.Is(err, portfolio.ErrMissing) {
		return err
	}
	if uses(d.Portfolio, id) {
		return repository.ErrImageUsed
	}
	if d.PublishedSlug != nil {
		_, p, err := s.Store.Snapshot(ctx, *d.PublishedSlug)
		if err != nil {
			return err
		}
		if uses(p, id) {
			return repository.ErrImageUsed
		}
	}
	return s.Store.RemoveImage(ctx, user, id, d.Version)
}

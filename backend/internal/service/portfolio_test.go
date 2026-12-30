package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
)

type draftStub struct {
	PortfolioStore
	d       portfolio.Draft
	pending bool
}

func (s *draftStub) Draft(context.Context, string) (portfolio.Draft, error) {
	if s.pending {
		return s.d, portfolio.ErrPending
	}
	return s.d, nil
}
func (s *draftStub) BeginDelete(context.Context, string, portfolio.Draft) error {
	s.pending = true
	return nil
}
func (s *draftStub) DeleteAllImages(_ context.Context, _ string, _ portfolio.Version) error {
	return errors.New("offline")
}

func TestPortfolioValidation(t *testing.T) {
	text := ""
	p := portfolio.Content{Profile: portfolio.Profile{DisplayName: "Ada", Headline: &text}, Bio: &text, Skills: []string{}, Experience: []portfolio.Job{}, Education: []portfolio.Education{}, Projects: []portfolio.Project{}, Links: []portfolio.Link{}}
	data, err := checkContent(p)
	if err != nil || len(data) > 0 {
		t.Fatal(err)
	}
	p.Links = []portfolio.Link{{Label: &text, URL: "javascript:alert(1)"}}
	if _, err = checkContent(p); err != portfolio.ErrInvalid {
		t.Fatal(err)
	}
	p.Links[0].URL = "https://example.org"
	p.Projects = []portfolio.Project{{Title: &text, Description: &text, URL: new("javascript:alert(1)")}}
	if _, err = checkContent(p); err != portfolio.ErrInvalid {
		t.Fatalf("unsafe project URL: got %v", err)
	}
	p.Projects[0].URL = &text
	if _, err = checkContent(p); err != nil {
		t.Fatalf("optional project URL: %v", err)
	}
	p.Bio = new(strings.Repeat("a", 100000))
	if _, err = checkContent(p); err != portfolio.ErrLarge {
		t.Fatal(err)
	}
}

func TestDeleteRequiresOriginalVersion(t *testing.T) {
	v := portfolio.Version{ID: "a", Revision: 1}
	stub := &draftStub{d: portfolio.Draft{Version: v}}
	svc := PortfolioService{Store: stub}
	if err := svc.Delete(t.Context(), "u", portfolio.Version{ID: "b", Revision: 1}); err != portfolio.ErrStale || stub.pending {
		t.Fatal(err)
	}
	if err := svc.Delete(t.Context(), "u", v); err != portfolio.ErrCleanup || !stub.pending {
		t.Fatal(err)
	}
}

func TestInvalidPublicSlug(t *testing.T) {
	if _, err := (PortfolioService{}).Public(t.Context(), "INVALID"); err != portfolio.ErrMissing {
		t.Fatalf("expected not found, got %v", err)
	}
}

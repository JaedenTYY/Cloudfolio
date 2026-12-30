package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
)

// PortfolioStore defines the persistence boundary for portfolio operations.
type PortfolioStore interface {
	cleanupStore
	Draft(context.Context, string) (portfolio.Draft, error)
	Public(context.Context, string) (portfolio.Content, error)
	Save(context.Context, string, portfolio.Draft, []string) error
	Publish(context.Context, string, portfolio.Draft, *string, []string) error
	BeginDelete(context.Context, string, portfolio.Draft) error
	DeleteAllImages(context.Context, string, portfolio.Version) error
}

// PortfolioService coordinates draft revisions and publication.
type PortfolioService struct{ Store PortfolioStore }

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
var imagePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)

func validSlug(s string) bool { return len(s) >= 3 && len(s) <= 40 && slugPattern.MatchString(s) }
func validLink(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}

func checkContent(p portfolio.Content) ([]string, error) {
	if strings.TrimSpace(p.Profile.DisplayName) == "" || p.Profile.Headline == nil || p.Bio == nil || p.Skills == nil || p.Experience == nil || p.Education == nil || p.Projects == nil || p.Links == nil {
		return nil, portfolio.ErrInvalid
	}
	for _, skill := range p.Skills {
		if strings.TrimSpace(skill) == "" {
			return nil, portfolio.ErrInvalid
		}
	}
	for _, j := range p.Experience {
		if j.Company == nil || j.Role == nil || j.Period == nil {
			return nil, portfolio.ErrInvalid
		}
	}
	for _, e := range p.Education {
		if e.School == nil || e.Qualification == nil || e.Period == nil {
			return nil, portfolio.ErrInvalid
		}
	}
	for _, l := range p.Links {
		if l.Label == nil || !validLink(l.URL) {
			return nil, portfolio.ErrInvalid
		}
	}
	ids := make(map[string]bool)
	if id := p.Profile.ImageID; id != nil {
		ids[*id] = true
	}
	for _, project := range p.Projects {
		if project.Title == nil || project.Description == nil || project.URL == nil || (*project.URL != "" && !validLink(*project.URL)) {
			return nil, portfolio.ErrInvalid
		}
		if project.ImageID != nil {
			ids[*project.ImageID] = true
		}
	}
	// A publish can reserve three of DynamoDB's 100 transaction slots.
	if len(ids) > 97 {
		return nil, portfolio.ErrLarge
	}
	images := make([]string, 0, len(ids))
	for id := range ids {
		if !imagePattern.MatchString(id) {
			return nil, portfolio.ErrInvalid
		}
		images = append(images, id)
	}
	data, err := json.Marshal(p)
	if err != nil || len(data) >= 100000 {
		return nil, portfolio.ErrLarge
	}
	return images, nil
}

// Draft returns the draft or the version pending cleanup.
func (s PortfolioService) Draft(ctx context.Context, user string) (portfolio.Draft, error) {
	return s.Store.Draft(ctx, user)
}

// Save checks the content and revision before a conditional write.
func (s PortfolioService) Save(ctx context.Context, user string, v portfolio.Version, p portfolio.Content) (portfolio.Draft, error) {
	var d portfolio.Draft
	ids, err := checkContent(p)
	if err != nil {
		return d, err
	}
	if v.Revision == 0 {
		if v.ID != "" {
			return d, portfolio.ErrInvalid
		}
		d.ID = rand.Text()
	} else {
		d, err = s.Store.Draft(ctx, user)
		if err != nil {
			return d, err
		}
		if d.Version != v {
			return d, portfolio.ErrConflict
		}
	}
	previous := d.Portfolio
	d.Revision++
	d.Portfolio = p
	err = s.Store.Save(ctx, user, d, ids)
	if errors.Is(err, portfolio.ErrPending) {
		current, readErr := s.Store.Draft(ctx, user)
		if readErr == nil {
			return current, portfolio.ErrConflict
		}
		return current, readErr
	}
	if err == nil {
		prune(ctx, s.Store, user, d, detached(previous, p))
	}
	return d, err
}

func detached(old, next portfolio.Content) []string {
	var ids []string
	add := func(id *string) {
		if id != nil && !uses(next, *id) && !slices.Contains(ids, *id) {
			ids = append(ids, *id)
		}
	}
	add(old.Profile.ImageID)
	for _, pr := range old.Projects {
		add(pr.ImageID)
	}
	return ids
}

// Publish uses a nil slug to withdraw the current snapshot.
func (s PortfolioService) Publish(ctx context.Context, user string, v portfolio.Version, slug *string) (portfolio.Draft, error) {
	if slug != nil && !validSlug(*slug) {
		return portfolio.Draft{}, portfolio.ErrInvalid
	}
	d, err := s.Store.Draft(ctx, user)
	if err != nil {
		return d, err
	}
	if d.Version != v {
		return d, portfolio.ErrConflict
	}
	old := d.PublishedSlug
	d.PublishedSlug = slug
	d.Revision++
	var ids []string
	if slug != nil {
		ids, err = checkContent(d.Portfolio)
		if err != nil {
			return d, err
		}
	}
	var previous portfolio.Content
	if old != nil {
		owner, snap, readErr := s.Store.Snapshot(ctx, *old)
		if readErr != nil && !errors.Is(readErr, portfolio.ErrMissing) {
			return d, readErr
		}
		if readErr == nil && owner != user {
			return d, portfolio.ErrConflict
		}
		previous = snap
	}
	err = s.Store.Publish(ctx, user, d, old, ids)
	if err == nil {
		prune(ctx, s.Store, user, d, detached(previous, d.Portfolio))
	}
	return d, err
}

// Public returns only the snapshot associated with a slug.
func (s PortfolioService) Public(ctx context.Context, slug string) (portfolio.Content, error) {
	if !validSlug(slug) {
		return portfolio.Content{}, portfolio.ErrMissing
	}
	return s.Store.Public(ctx, slug)
}

// Delete can resume a failed cleanup from the persisted version.
func (s PortfolioService) Delete(ctx context.Context, user string, v portfolio.Version) error {
	d, err := s.Store.Draft(ctx, user)
	pending := errors.Is(err, portfolio.ErrPending)
	if err != nil && !pending {
		return err
	}
	if d.Version != v {
		return portfolio.ErrStale
	}
	if !pending {
		if err = s.Store.BeginDelete(ctx, user, d); err != nil {
			return err
		}
	}
	if err = s.Store.DeleteAllImages(ctx, user, v); err != nil {
		return portfolio.ErrCleanup
	}
	return nil
}

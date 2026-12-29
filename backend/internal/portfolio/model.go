// Package portfolio defines the draft and the fields safe to publish.
package portfolio

import "errors"

// Domain errors carry stable API codes.
var (
	ErrMedia    = errors.New("unsupported_media")
	ErrMissing  = errors.New("not_found")
	ErrConflict = errors.New("revision_conflict")
	ErrSlug     = errors.New("slug_taken")
	ErrInvalid  = errors.New("invalid_input")
	ErrLarge    = errors.New("too_large")
	ErrPending  = errors.New("deletion_pending")
	ErrCleanup  = errors.New("cleanup_incomplete")
	ErrStale    = errors.New("precondition_failed")
)

// Version identifies one revision within a single draft lifetime.
type Version struct {
	ID       string `json:"draftId"`
	Revision int64  `json:"revision"`
}

// Draft contains owner-only state alongside the editable content.
type Draft struct {
	Version
	Portfolio     Content `json:"portfolio"`
	PublishedSlug *string `json:"publishedSlug"`
}

// Content is the allowlist for a public snapshot.
type Content struct {
	Profile    Profile     `json:"profile"`
	Bio        *string     `json:"bio"`
	Skills     []string    `json:"skills"`
	Experience []Job       `json:"experience"`
	Education  []Education `json:"education"`
	Projects   []Project   `json:"projects"`
	Links      []Link      `json:"links"`
}

// Profile contains the public identity, separate from the login account.
type Profile struct {
	DisplayName string  `json:"displayName"`
	Headline    *string `json:"headline"`
	ImageID     *string `json:"imageId"`
}

// Job describes one experience entry.
type Job struct {
	Company *string `json:"company"`
	Role    *string `json:"role"`
	Period  *string `json:"period"`
}

// Education describes one qualification.
type Education struct {
	School        *string `json:"school"`
	Qualification *string `json:"qualification"`
	Period        *string `json:"period"`
}

// Project references an optional owner image.
type Project struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	URL         *string `json:"url"`
	ImageID     *string `json:"imageId"`
}

// Link pairs display text with an HTTP(S) destination.
type Link struct {
	Label *string `json:"label"`
	URL   string  `json:"url"`
}

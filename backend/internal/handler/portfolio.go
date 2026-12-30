package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
	"github.com/jaedentyy/cloudfolio/backend/internal/service"
)

// PortfolioHandler serves owner operations and anonymous snapshot reads.
type PortfolioHandler struct{ Service service.PortfolioService }

func decode(c *gin.Context, target any) error {
	if c.ContentType() != "application/json" {
		return portfolio.ErrMedia
	}
	reader := http.MaxBytesReader(c.Writer, c.Request.Body, 110000)
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(target)
	if err == nil {
		if err = decoder.Decode(new(any)); errors.Is(err, io.EOF) {
			return nil
		}
	}
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		return portfolio.ErrLarge
	}
	return portfolio.ErrInvalid
}

var tagPattern = regexp.MustCompile(`^"([a-zA-Z0-9_-]{1,128})-([1-9][0-9]*)"$`)

// Owner takes identity exclusively from trusted middleware.
func (h PortfolioHandler) Owner(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	user := c.GetString("userId")
	if user == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": "unauthenticated", "error": "Sign in first."})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	var d portfolio.Draft
	var err error
	switch c.Request.Method {
	case http.MethodGet:
		d, err = h.Service.Draft(ctx, user)
	case http.MethodPut:
		var in struct {
			DraftID   string            `json:"draftId"`
			Revision  *int64            `json:"revision"`
			Portfolio portfolio.Content `json:"portfolio"`
		}
		if err = decode(c, &in); err == nil {
			if in.Revision == nil || *in.Revision < 0 || (*in.Revision > 0 && in.DraftID == "") {
				err = portfolio.ErrInvalid
			} else {
				d, err = h.Service.Save(ctx, user, portfolio.Version{ID: in.DraftID, Revision: *in.Revision}, in.Portfolio)
			}
		}
	case http.MethodPost:
		var in struct {
			portfolio.Version
			Slug *string `json:"slug"`
		}
		if err = decode(c, &in); err == nil {
			if in.ID == "" || in.Revision < 1 || (c.FullPath() == "/api/v1/portfolio/publish") != (in.Slug != nil) {
				err = portfolio.ErrInvalid
			} else {
				d, err = h.Service.Publish(ctx, user, in.Version, in.Slug)
			}
		}
	case http.MethodDelete:
		match := tagPattern.FindStringSubmatch(c.GetHeader("If-Match"))
		if match == nil || c.Request.ContentLength != 0 {
			err = portfolio.ErrInvalid
			break
		}
		n, e := strconv.ParseInt(match[2], 10, 64)
		if e != nil {
			err = portfolio.ErrInvalid
			break
		}
		d.Version = portfolio.Version{ID: match[1], Revision: n}
		if err = h.Service.Delete(ctx, user, d.Version); err == nil {
			c.Status(http.StatusNoContent)
			return
		}
	}
	if err != nil {
		portfolioError(c, d.Version, err)
		return
	}
	c.Header("ETag", fmt.Sprintf(`"%s-%d"`, d.ID, d.Revision))
	c.JSON(http.StatusOK, d)
}

// Public returns only the snapshot associated with a slug.
func (h PortfolioHandler) Public(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	p, err := h.Service.Public(ctx, c.Param("slug"))
	if err != nil {
		portfolioError(c, portfolio.Version{}, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func portfolioError(c *gin.Context, v portfolio.Version, err error) {
	status := http.StatusConflict
	msg := "Reload the draft before trying again."
	switch err {
	case portfolio.ErrConflict:
	case portfolio.ErrSlug:
		msg = "Choose another slug."
	case portfolio.ErrInvalid:
		status = http.StatusBadRequest
		msg = "Invalid portfolio request."
	case portfolio.ErrMedia:
		status = http.StatusUnsupportedMediaType
		msg = "Send application/json."
	case portfolio.ErrLarge:
		status = http.StatusRequestEntityTooLarge
		msg = "Reduce portfolio size or image count."
	case portfolio.ErrMissing:
		status = http.StatusNotFound
		msg = "Portfolio not found."
	case portfolio.ErrStale:
		status = http.StatusPreconditionFailed
	case portfolio.ErrPending, portfolio.ErrCleanup:
		if err == portfolio.ErrCleanup {
			status = http.StatusServiceUnavailable
		}
		c.JSON(status, gin.H{"code": err.Error(), "error": "Retry deletion to finish cleanup.", "draftId": v.ID, "revision": v.Revision})
		return
	default:
		slog.Error("portfolio operation failed", "error_type", fmt.Sprintf("%T", err))
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": "unavailable", "error": "Storage unavailable."})
		return
	}
	c.JSON(status, gin.H{"code": err.Error(), "error": msg})
}

package handler

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
	"github.com/jaedentyy/cloudfolio/backend/internal/service"
	"io"
	"net/http"
	"time"
)

// Images caps request bytes before decoding and streams responses through Go.
type Images struct{ Service service.Images }

// Serve handles raw uploads, reads and removals.
func (h Images) Serve(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	user, id := c.GetString("userId"), c.Param("id")
	var err error
	switch c.Request.Method {
	case "POST":
		var data []byte
		data, err = io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20))
		if err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				err = portfolio.ErrLarge
			} else {
				err = portfolio.ErrInvalid
			}
			break
		}
		id, err = h.Service.Upload(ctx, user, c.ContentType(), data)
		if err == nil {
			c.JSON(201, gin.H{"imageId": id})
			return
		}
	case "GET":
		var r io.ReadCloser
		var mime string
		r, mime, err = h.Service.Open(ctx, user, c.Param("slug"), id)
		if err == nil {
			defer func() { _ = r.Close() }()
			c.DataFromReader(200, -1, mime, r, nil)
			return
		}
	case "DELETE":
		err = h.Service.Remove(ctx, user, id)
		if err == nil {
			c.Status(204)
			return
		}
	}
	if err == repository.ErrImageUsed || err == portfolio.ErrPending {
		c.JSON(409, gin.H{"code": err.Error(), "error": "Image is in use or deletion is pending."})
		return
	}
	if c.Request.Method == http.MethodPost && err == portfolio.ErrConflict {
		c.JSON(409, gin.H{"code": "upload_conflict", "error": "Another upload changed the image list. Please try the upload again."})
		return
	}
	if err == service.ErrImageLimit {
		c.JSON(413, gin.H{"code": "image_limit", "error": "This account has reached its 256-image limit. Remove unused images before uploading."})
		return
	}
	if err == portfolio.ErrLarge {
		c.JSON(413, gin.H{"code": "too_large", "error": "Use at most 2 MB, 4096 pixels per side and 4 million pixels in total."})
		return
	}
	if err == portfolio.ErrMedia {
		c.JSON(415, gin.H{"code": "unsupported_media", "error": "Choose a JPEG, PNG or WebP image."})
		return
	}
	portfolioError(c, portfolio.Version{}, err)
}

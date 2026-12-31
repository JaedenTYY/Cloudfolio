package server

import (
	"bytes"
	"html"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/jaedentyy/cloudfolio/backend/internal/web"
)

func spaFallbackHandler(distFS fs.FS, behindTLS bool) gin.HandlerFunc {
	hasAssets := web.HasBuiltAssets(distFS)
	var fileServer http.Handler
	var packed map[string][]byte
	if hasAssets {
		fileServer = http.FileServer(http.FS(distFS))
		packed = gzipAssets(distFS)
	}

	return func(c *gin.Context) {
		reqPath := c.Request.URL.Path

		// Never serve SPA HTML for unknown API or health routes.
		if reqPath == "/api" || strings.HasPrefix(reqPath, "/api/") || reqPath == "/healthz" {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}

		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}

		if !hasAssets {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "frontend assets are not embedded; run Vite dev server locally or build with `make build`",
			})
			return
		}

		cleaned := path.Clean("/" + reqPath)
		relPath := strings.TrimPrefix(cleaned, "/")

		if relPath != "" && relPath != "index.html" && fs.ValidPath(relPath) {
			if info, err := fs.Stat(distFS, relPath); err == nil && !info.IsDir() {
				if strings.HasPrefix(relPath, "assets/") {
					c.Header("Cache-Control", "public, max-age=31536000, immutable")
				}
				if serveGzip(c.Writer, c.Request, relPath, packed) {
					return
				}
				c.Request.URL.Path = "/" + relPath
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}
		}

		// Hashed chunks from another release must never fall back to HTML.
		if relPath == "assets" || strings.HasPrefix(relPath, "assets/") {
			c.Header("Cache-Control", "no-store")
			c.Status(http.StatusNotFound)
			return
		}

		indexHTML, err := fs.ReadFile(distFS, "index.html")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load frontend entrypoint"})
			return
		}

		// Crawlers need an absolute image URL before React runs. The ALB terminates TLS.
		scheme := "http"
		if behindTLS || c.Request.TLS != nil {
			scheme = "https"
		}
		image := url.URL{Scheme: scheme, Host: c.Request.Host, Path: "/share-preview.png"}
		indexHTML = bytes.ReplaceAll(indexHTML, []byte(image.Path), []byte(html.EscapeString(image.String())))
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	}
}

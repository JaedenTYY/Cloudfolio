package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
	"github.com/jaedentyy/cloudfolio/backend/internal/config"
	"github.com/jaedentyy/cloudfolio/backend/internal/handler"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
	"github.com/jaedentyy/cloudfolio/backend/internal/service"
)

func newTestRouter(t *testing.T, frontendFS fstest.MapFS) http.Handler {
	t.Helper()

	repo := repository.NewSystemHealthRepository()
	svc := service.NewHealthService(repo, "test")
	healthHandler := handler.NewHealthHandler(svc)

	router, err := NewRouter(Dependencies{
		Config: config.Config{
			AppEnv: "test",
			Port:   "8080",
		},
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		HealthHandler: healthHandler,
		FrontendFS:    frontendFS,
	})
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}

	return router
}

func TestShareImageUsesPageOrigin(t *testing.T) {
	files := fstest.MapFS{
		"index.html": {Data: []byte(`<meta property="og:image" content="/share-preview.png"><meta name="twitter:image" content="/share-preview.png">`)},
	}
	for _, tc := range []struct {
		origin, want string
		behindTLS    bool
	}{
		{"http://localhost:8080", "http://localhost:8080", false},
		{"http://portfolio.example", "https://portfolio.example", true},
		{"https://portfolio.example", "https://portfolio.example", false},
	} {
		router := gin.New()
		router.NoRoute(spaFallbackHandler(files, tc.behindTLS))
		req := httptest.NewRequest(http.MethodGet, tc.origin+"/p/test?draft=private", nil)
		req.Header.Set("X-Forwarded-Host", "other.example")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || strings.Count(rec.Body.String(), `content="`+tc.want+`/share-preview.png"`) != 2 {
			t.Errorf("wrong share image for %s: %s", tc.origin, rec.Body)
		}
	}
}

func TestRouterHealthz(t *testing.T) {
	router := newTestRouter(t, nil)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want %q", got, "nosniff")
	}
	if got := rec.Header().Get("X-Release"); got != "local" {
		t.Errorf("X-Release = %q, want local", got)
	}

	var payload service.HealthStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to parse healthz JSON: %v", err)
	}
	if payload.Status != "ok" || payload.Service != "cloudfolio" {
		t.Errorf("unexpected health payload: %+v", payload)
	}
}

func TestRouterServesEmbeddedSPAAndAssets(t *testing.T) {
	frontendFS := fstest.MapFS{
		"index.html":          {Data: []byte("<!doctype html><html><body>CloudFolio</body></html>")},
		"assets/app-12345.js": {Data: []byte("console.log('cloudfolio');")},
	}
	router := newTestRouter(t, frontendFS)

	// Root route serves index.html
	rootReq := httptest.NewRequest(http.MethodGet, "/", nil)
	rootRec := httptest.NewRecorder()
	router.ServeHTTP(rootRec, rootReq)
	if rootRec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", rootRec.Code, http.StatusOK)
	}
	if !strings.Contains(rootRec.Body.String(), "CloudFolio") {
		t.Errorf("GET / body = %q, expected CloudFolio HTML", rootRec.Body.String())
	}

	// Client-side SPA route falls back to index.html
	spaReq := httptest.NewRequest(http.MethodGet, "/p/student-demo", nil)
	spaRec := httptest.NewRecorder()
	router.ServeHTTP(spaRec, spaReq)
	if spaRec.Code != http.StatusOK {
		t.Fatalf("GET /u/student-demo status = %d, want %d", spaRec.Code, http.StatusOK)
	}
	if !strings.Contains(spaRec.Body.String(), "CloudFolio") {
		t.Errorf("SPA route body = %q, expected index.html fallback", spaRec.Body.String())
	}

	// Static asset served directly with immutable cache header
	assetReq := httptest.NewRequest(http.MethodGet, "/assets/app-12345.js", nil)
	assetRec := httptest.NewRecorder()
	router.ServeHTTP(assetRec, assetReq)
	if assetRec.Code != http.StatusOK {
		t.Fatalf("GET /assets/app-12345.js status = %d, want %d", assetRec.Code, http.StatusOK)
	}
	if got := assetRec.Header().Get("Cache-Control"); !strings.Contains(got, "immutable") {
		t.Errorf("asset Cache-Control = %q, expected immutable", got)
	}

	for _, method := range []string{http.MethodGet, http.MethodHead} {
		for _, path := range []string{"/assets", "/assets/missing.js?v=1", "/assets/missing.css"} {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
			if rec.Code != http.StatusNotFound || strings.Contains(rec.Header().Get("Content-Type"), "text/html") || rec.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("%s %s returned %d %v %q", method, path, rec.Code, rec.Header(), rec.Body.String())
			}
		}
	}

	// Unknown /api/* route returns 404 JSON rather than index.html
	apiReq := httptest.NewRequest(http.MethodGet, "/api/v1/does-not-exist", nil)
	apiRec := httptest.NewRecorder()
	router.ServeHTTP(apiRec, apiReq)
	if apiRec.Code != http.StatusNotFound {
		t.Fatalf("GET /api/v1/does-not-exist status = %d, want %d", apiRec.Code, http.StatusNotFound)
	}
	if !strings.Contains(apiRec.Header().Get("Content-Type"), "application/json") {
		t.Errorf("API 404 Content-Type = %q, want application/json", apiRec.Header().Get("Content-Type"))
	}
}

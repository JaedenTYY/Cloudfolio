package server

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
)

func TestAssetsUseGzipOnlyWhenAccepted(t *testing.T) {
	script := strings.Repeat("console.log('cloudfolio');\n", 200)
	files := fstest.MapFS{
		"index.html":         {Data: []byte("<!doctype html><title>CloudFolio</title>")},
		"assets/app-1.js":    {Data: []byte(script)},
		"assets/app-1.css":   {Data: []byte(strings.Repeat("body{color:green}\n", 200))},
		"assets/tiny-1.js":   {Data: []byte("1")},
		"assets/photo-1.png": {Data: []byte(strings.Repeat("png", 200))},
	}
	router := gin.New()
	router.NoRoute(spaFallbackHandler(files, false))
	send := func(method, path, accept string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if accept != "" {
			req.Header.Set("Accept-Encoding", accept)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	for _, tc := range []struct {
		path, accept, contentType string
		zipped                    bool
	}{
		{"/assets/app-1.js", "gzip, deflate, br, zstd", "text/javascript; charset=utf-8", true},
		{"/assets/app-1.css", "br;q=1.0, gzip;q=0.8", "text/css; charset=utf-8", true},
		{"/assets/app-1.js", "", "text/javascript; charset=utf-8", false},
		{"/assets/app-1.js", "identity", "text/javascript; charset=utf-8", false},
		{"/assets/app-1.js", "gzip;q=0", "text/javascript; charset=utf-8", false},
		{"/assets/tiny-1.js", "gzip", "text/javascript; charset=utf-8", false},
		{"/assets/photo-1.png", "gzip", "image/png", false},
		{"/p/demo", "gzip", "text/html; charset=utf-8", false},
	} {
		rec := send(http.MethodGet, tc.path, tc.accept)
		zipped := rec.Header().Get("Content-Encoding") == "gzip"
		if rec.Code != http.StatusOK || zipped != tc.zipped || rec.Header().Get("Content-Type") != tc.contentType {
			t.Errorf("GET %s with %q returned %d %v", tc.path, tc.accept, rec.Code, rec.Header())
		}
	}

	// The browser must get the same script back after unzipping it.
	rec := send(http.MethodGet, "/assets/app-1.js", "gzip")
	size := rec.Body.Len()
	if size >= len(script) || rec.Header().Get("Content-Length") != strconv.Itoa(size) {
		t.Errorf("sent %d of %d bytes with headers %v", size, len(script), rec.Header())
	}
	if rec.Header().Get("Vary") != "Accept-Encoding" || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("wrong cache headers: %v", rec.Header())
	}
	zr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("open gzip body: %v", err)
	}
	if body, err := io.ReadAll(zr); err != nil || string(body) != script {
		t.Errorf("unzipped script differs: %v", err)
	}

	if rec := send(http.MethodGet, "/assets/app-1.js", ""); rec.Body.String() != script || rec.Header().Get("Vary") != "Accept-Encoding" {
		t.Errorf("wrong original script: %v", rec.Header())
	}
	if rec := send(http.MethodHead, "/assets/app-1.js", "gzip"); rec.Code != http.StatusOK || rec.Body.Len() != 0 || rec.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("wrong HEAD response: %d %v", rec.Code, rec.Header())
	}
	if rec := send(http.MethodGet, "/assets/missing.js", "gzip"); rec.Code != http.StatusNotFound || rec.Header().Get("Content-Encoding") != "" {
		t.Errorf("wrong missing asset response: %d %v", rec.Code, rec.Header())
	}
}

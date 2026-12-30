package server

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jaedentyy/cloudfolio/backend/internal/config"
	"github.com/jaedentyy/cloudfolio/backend/internal/handler"
)

func TestPortfolioBoundary(t *testing.T) {
	for _, tc := range []struct {
		fake                      bool
		token, method, path, body string
		want                      int
	}{
		{false, "", "GET", "/api/v1/portfolio", "", 401},
		{false, "", "GET", "/api/v1/public/INVALID", "", 404},
		{true, "", "PUT", "/api/v1/portfolio", "{}", 403},
		{true, "local-test", "PUT", "/api/v1/portfolio", `{"ownerId":"other","revision":0}`, 400},
		{true, "local-test", "PUT", "/api/v1/portfolio", "{} {}", 400},
		{true, "local-test", "DELETE", "/api/v1/portfolio", "", 400},
		{true, "local-test", "POST", "/api/v1/portfolio/publish", `{"draftId":"a","revision":1}`, 400},
	} {
		r, err := NewRouter(Dependencies{Config: config.Config{AppEnv: "test", FakeLogin: tc.fake}, HealthHandler: &handler.HealthHandler{}, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", tc.token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Fatalf("%s %s got %d want %d", tc.method, tc.path, w.Code, tc.want)
		}
	}
}

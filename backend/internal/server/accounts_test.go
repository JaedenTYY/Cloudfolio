package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jaedentyy/cloudfolio/backend/internal/config"
	"github.com/jaedentyy/cloudfolio/backend/internal/handler"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
	"github.com/jaedentyy/cloudfolio/backend/internal/service"
	"image"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestAccountAndImageLocal(t *testing.T) {
	if os.Getenv("DYNAMODB_ENDPOINT") == "" {
		t.Skip("requires DynamoDB Local")
	}
	t.Setenv("FAKE_LOGIN", "false")
	t.Setenv("S3_BUCKET_NAME", "test-images")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, err := repository.NewStorage(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.InitLocalTable(ctx); err != nil {
		t.Fatal(err)
	}
	var img bytes.Buffer
	if err = png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	objects := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/test-images/images/") {
			t.Error("invalid key")
		}
		switch r.Method {
		case "PUT":
			if _, e := png.Decode(r.Body); e != nil {
				t.Error(e)
			}
		case "GET":
			_, _ = w.Write(img.Bytes())
		case "DELETE":
			w.WriteHeader(204)
		default:
			t.Error(r.Method)
		}
	}))
	defer objects.Close()
	db.S3 = s3.New(s3.Options{Region: cfg.AWSRegion, UsePathStyle: true, BaseEndpoint: &objects.URL, Credentials: credentials.NewStaticCredentialsProvider(rand.Text(), rand.Text(), "")})
	r, err := NewRouter(Dependencies{Config: cfg, HealthHandler: &handler.HealthHandler{}, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Accounts: handler.Accounts{Service: service.Accounts{Store: db}}, Images: handler.Images{Service: service.Images{Store: db}}, Portfolio: handler.PortfolioHandler{Service: service.PortfolioService{Store: db}}})
	if err != nil {
		t.Fatal(err)
	}
	var cookie, csrf string
	call := func(method, path, body string, want int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if path == "images" {
			req.Header.Set("Content-Type", "image/png")
		}
		req.Header.Set("Cookie", cookie)
		req.Header.Set("X-CSRF-Token", csrf)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		if path == "login" && want == 200 {
			c := w.Result().Cookies()[0]
			if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
				t.Fatal("cookie flags")
			}
			cookie = c.Name + "=" + c.Value
		}
		var out map[string]any
		if strings.Contains(w.Header().Get("Content-Type"), "json") {
			if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
				t.Fatal(e)
			}
		}
		return out
	}
	auth := `{"email":"` + rand.Text() + `@example.org","password":"` + rand.Text() + `"}`
	call("POST", "register", auth, 201)
	call("POST", "register", auth, 409)
	call("POST", "login", auth, 200)
	first := cookie
	csrf = call("POST", "login", auth, 200)["csrfToken"].(string)
	second := cookie
	call("GET", "me", "", 200)
	call("POST", "images", strings.Repeat("x", 2<<20+1), 413)
	id := call("POST", "images", img.String(), 201)["imageId"].(string)
	call("GET", "images/"+id, "", 200)
	slug := strings.ToLower(rand.Text())
	draft := call("PUT", "portfolio", `{"revision":0,"portfolio":{"profile":{"displayName":"Ada","headline":"","imageId":"`+id+`"},"bio":"","skills":[],"experience":[],"education":[],"projects":[],"links":[]}}`, 200)
	call("POST", "portfolio/publish", `{"draftId":"`+draft["draftId"].(string)+`","revision":1,"slug":"`+slug+`"}`, 200)
	call("DELETE", "images/"+id, "", 409)
	cookie = ""
	call("GET", "images/"+id, "", 401)
	call("GET", "public/"+slug+"/images/"+id, "", 200)
	call("GET", "public/"+slug+"/images/secret", "", 404)
	other := `{"email":"` + rand.Text() + `@example.org","password":"` + rand.Text() + `"}`
	call("POST", "register", other, 201)
	original := csrf
	csrf = call("POST", "login", other, 200)["csrfToken"].(string)
	call("GET", "images/"+id, "", 404)
	call("DELETE", "images/"+id, "", 404)
	call("GET", "portfolio", "", 404)
	csrf = ""
	call("POST", "logout-all", "", 403)
	csrf = original
	cookie = second
	// Replacing a draft image preserves the public copy until republish.
	next := call("POST", "images", img.String(), 201)["imageId"].(string)
	save := func(rev int, image string) {
		call("PUT", "portfolio", fmt.Sprintf(`{"draftId":"%s","revision":%d,"portfolio":{"profile":{"displayName":"Ada","headline":"","imageId":%s},"bio":"","skills":[],"experience":[],"education":[],"projects":[],"links":[]}}`, draft["draftId"], rev, image), 200)
	}
	save(2, `"`+next+`"`)
	call("GET", "public/"+slug+"/images/"+id, "", 200)
	call("POST", "portfolio/publish", `{"draftId":"`+draft["draftId"].(string)+`","revision":3,"slug":"`+slug+`"}`, 200)
	call("GET", "images/"+id, "", 404)
	call("GET", "public/"+slug+"/images/"+next, "", 200)
	save(4, "null")
	call("POST", "portfolio/unpublish", `{"draftId":"`+draft["draftId"].(string)+`","revision":5}`, 200)
	call("GET", "images/"+next, "", 404)
	private := call("POST", "images", img.String(), 201)["imageId"].(string)
	save(6, `"`+private+`"`)
	save(7, "null")
	call("GET", "images/"+private, "", 404)
	call("POST", "logout-all", "", 204)
	cookie = first
	call("GET", "me", "", 401)
	csrf = call("POST", "login", auth, 200)["csrfToken"].(string)
	call("POST", "logout", "", 204)
	call("GET", "me", "", 401)
}

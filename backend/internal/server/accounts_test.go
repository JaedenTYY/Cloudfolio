package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"github.com/jaedentyy/cloudfolio/backend/internal/config"
	"github.com/jaedentyy/cloudfolio/backend/internal/handler"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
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
	t.Setenv("COOKIE_SECURE", "true")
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
		if path == "register" || path == "login" {
			pre := httptest.NewRecorder()
			r.ServeHTTP(pre, httptest.NewRequest("GET", "/api/v1/csrf", nil))
			var challenge struct {
				CSRF string `json:"csrfToken"`
			}
			if err := json.Unmarshal(pre.Body.Bytes(), &challenge); err != nil {
				t.Fatal(err)
			}
			req.AddCookie(pre.Result().Cookies()[0])
			req.Header.Set("X-CSRF-Token", challenge.CSRF)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		if path == "password" && want == 200 {
			c := w.Result().Cookies()[0]
			if !c.Secure || !c.HttpOnly || c.MaxAge != 3600 {
				t.Fatal("expected a secure replacement cookie")
			}
			cookie = c.Name + "=" + c.Value
		}
		if path == "login" && want == 200 {
			responseCookies := w.Result().Cookies()
			if len(responseCookies) != 2 || !strings.HasSuffix(responseCookies[1].Name, "cloudfolio_preauth") || responseCookies[1].MaxAge >= 0 {
				t.Fatal("login did not clear the pre-auth cookie")
			}
			c := responseCookies[0]
			if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 3600 || strings.Count(c.Value, ".") != 2 {
				t.Fatal("expected one-hour JWT cookie with secure flags")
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
	if call("POST", "register", `{"email":"test@example.com","password":"Password12345678"}`, 400)["code"] != "weak_password" {
		t.Fatal("expected weak_password from direct registration")
	}
	call("POST", "register", auth, 201)
	call("POST", "register", auth, 409)
	call("POST", "login", auth, 200)
	first := cookie
	login := call("POST", "login", auth, 200)
	csrf = login["csrfToken"].(string)
	second := cookie
	cookie += "x"
	call("GET", "me", "", 401)
	cookie = second
	me := call("GET", "me", "", 200)
	if remaining := me["expiresIn"].(float64); remaining <= 0 || remaining > login["expiresIn"].(float64) || login["expiresIn"].(float64) > 3600 {
		t.Fatal("reading /me should report remaining time without renewing the session")
	}
	if login["expiresAt"] != me["expiresAt"] || int64(me["expiresAt"].(float64)) <= time.Now().Unix() {
		t.Fatal("login and /me must report the same future deadline")
	}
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
	// Changing the password keeps this browser signed in and ends the other session.
	other, otherCSRF := cookie, csrf
	csrf = call("POST", "login", auth, 200)["csrfToken"].(string)
	var account struct{ Email, Password string }
	if err := json.Unmarshal([]byte(auth), &account); err != nil {
		t.Fatal(err)
	}
	change := func(current, next string) string {
		return fmt.Sprintf(`{"currentPassword":"%s","newPassword":"%s"}`, current, next)
	}
	token := csrf
	csrf = ""
	call("POST", "password", change(account.Password, "river-stone-77"), 403)
	csrf = token
	if call("POST", "password", change("wrong-password", "river-stone-77"), 400)["code"] != "wrong_password" {
		t.Fatal("expected wrong_password")
	}
	if call("POST", "password", change(account.Password, account.Password), 400)["code"] != "same_password" {
		t.Fatal("expected same_password")
	}
	if call("POST", "password", change(account.Password, "password1"), 400)["code"] != "weak_password" {
		t.Fatal("expected weak_password")
	}
	call("GET", "me", "", 200)
	stale := cookie
	csrf = call("POST", "password", change(account.Password, "river-stone-77"), 200)["csrfToken"].(string)
	if call("GET", "me", "", 200)["csrfToken"] != csrf {
		t.Fatal("expected the replacement session")
	}
	current, currentCSRF := cookie, csrf
	for _, old := range []string{other, stale} {
		cookie, csrf = old, otherCSRF
		call("GET", "me", "", 401)
	}
	call("POST", "login", auth, 401)
	call("POST", "login", fmt.Sprintf(`{"email":"%s","password":"river-stone-77"}`, account.Email), 200)
	cookie, csrf = current, currentCSRF
	// A change based on an older account version must not overwrite a newer one.
	late := repository.Account{UserID: me["userId"].(string), Salt: []byte("late"), Hash: []byte("late"), Version: 1}
	if err := db.ChangePassword(ctx, late, "late", repository.Session{}); err != portfolio.ErrConflict {
		t.Fatalf("expected a conflict, got %v", err)
	}
	call("POST", "logout", "", 204)
	call("GET", "me", "", 401)
}

func TestPreAuthAndLogPrivacy(t *testing.T) {
	var logs bytes.Buffer
	r, err := NewRouter(Dependencies{Config: config.Config{AppEnv: "production", CookieSecure: true}, Logger: slog.New(slog.NewJSONHandler(&logs, nil))})
	if err != nil {
		t.Fatal(err)
	}
	pre := httptest.NewRecorder()
	r.ServeHTTP(pre, httptest.NewRequest("GET", "/api/v1/csrf", nil))
	cookies := pre.Result().Cookies()
	if pre.Code != 200 || pre.Header().Get("Cache-Control") != "no-store" || len(cookies) != 1 {
		t.Fatal("missing pre-auth challenge")
	}
	c := cookies[0]
	if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || !strings.HasPrefix(c.Name, "__Host-") || c.Path != "/" || c.Value == "" {
		t.Fatal("insecure challenge")
	}
	for _, path := range []string{"login", "register"} {
		for _, token := range []string{"", "wrong", c.Value} {
			req := httptest.NewRequest("POST", "/api/v1/"+path, strings.NewReader("{}"))
			if token != c.Value {
				req.AddCookie(c)
			}
			req.Header.Set("X-CSRF-Token", token)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != 403 {
				t.Fatalf("%s accepted invalid pre-auth token: %d", path, rec.Code)
			}
		}
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/v1/public/private@example.org?token=private-query", nil)
	req.RemoteAddr = "192.0.2.42:54321"
	r.ServeHTTP(rec, req)
	if !strings.Contains(logs.String(), "/api/v1/public/:slug") {
		t.Fatal("missing route template")
	}
	r.GET("/test-panic", func(_ *gin.Context) { panic("sensitive-payload") })
	failure := httptest.NewRecorder()
	r.ServeHTTP(failure, httptest.NewRequest("GET", "/test-panic", nil))
	if failure.Code != 500 || !strings.Contains(logs.String(), `"status":500`) || strings.Contains(failure.Body.String(), "sensitive-payload") {
		t.Fatal("missing safe panic response or log")
	}
	for _, private := range []string{"private@example.org", "private-query", "192.0.2.42", c.Value, "sensitive-payload"} {
		if strings.Contains(logs.String(), private) {
			t.Fatal("request log contains personal data or credentials")
		}
	}
}

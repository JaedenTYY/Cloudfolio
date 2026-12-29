package repository_test

import (
	"context"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jaedentyy/cloudfolio/backend/internal/config"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
	"github.com/jaedentyy/cloudfolio/backend/internal/service"
)

func TestPortfolioLocal(t *testing.T) {
	if os.Getenv("DYNAMODB_ENDPOINT") == "" {
		t.Skip("set DYNAMODB_ENDPOINT to run the emulator test")
	}
	t.Setenv("FAKE_LOGIN", "false")
	t.Setenv("S3_BUCKET_NAME", "test-images")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	db, err := repository.NewStorage(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.InitLocalTable(ctx); err != nil {
		t.Fatal(err)
	}
	var deleted atomic.Bool
	objects := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || !strings.HasSuffix(r.URL.Path, "/pic") {
			t.Errorf("unexpected object request %s", r.URL.Path)
		}
		deleted.Store(true)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer objects.Close()
	db.S3 = s3.New(s3.Options{Region: cfg.AWSRegion, UsePathStyle: true, BaseEndpoint: &objects.URL, Credentials: credentials.NewStaticCredentialsProvider(rand.Text(), rand.Text(), "")})
	svc := service.PortfolioService{Store: db}
	a, b := rand.Text(), rand.Text()
	slug, other := strings.ToLower(a), strings.ToLower(b)
	text := ""
	p := portfolio.Content{Profile: portfolio.Profile{DisplayName: "Ada", Headline: &text}, Bio: &text, Skills: []string{}, Experience: []portfolio.Job{}, Education: []portfolio.Education{}, Projects: []portfolio.Project{}, Links: []portfolio.Link{}}
	d, err := svc.Save(ctx, a, portfolio.Version{}, p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Save(ctx, a, portfolio.Version{}, p); err != portfolio.ErrConflict {
		t.Fatalf("duplicate create: %v", err)
	}
	d, err = svc.Publish(ctx, a, d.Version, &slug)
	if err != nil {
		t.Fatal(err)
	}
	stale := d
	p.Profile.DisplayName = "Private edit"
	d, err = svc.Save(ctx, a, d.Version, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Save(ctx, a, stale, nil); err != portfolio.ErrConflict {
		t.Fatalf("stale write: %v", err)
	}
	live, err := svc.Public(ctx, slug)
	if err != nil || live.Profile.DisplayName != "Ada" {
		t.Fatalf("draft leaked: %v %v", live, err)
	}
	second, err := svc.Save(ctx, b, portfolio.Version{}, p)
	if err != nil {
		t.Fatal(err)
	}
	second, err = svc.Publish(ctx, b, second.Version, &other)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Publish(ctx, b, second.Version, &slug); err != portfolio.ErrSlug {
		t.Fatalf("slug collision: %v", err)
	}
	if _, err = svc.Public(ctx, other); err != nil {
		t.Fatal("old slug lost", err)
	}
	if err = svc.Delete(ctx, b, second.Version); err != nil {
		t.Fatal(err)
	}
	d, err = svc.Publish(ctx, a, d.Version, &other)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Public(ctx, slug); err != portfolio.ErrMissing {
		t.Fatal("old slug still live", err)
	}
	d, err = svc.Publish(ctx, a, d.Version, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Public(ctx, other); err != portfolio.ErrMissing {
		t.Fatal("unpublish failed", err)
	}
	p.Profile.ImageID = new("pic")
	if _, err = svc.Save(ctx, a, d.Version, p); err != portfolio.ErrInvalid {
		t.Fatal("accepted unowned image", err)
	}
	_, err = db.DB.PutItem(ctx, &dynamodb.PutItemInput{TableName: &cfg.DynamoDBTableName, Item: map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: "USER#" + a}, "SK": &types.AttributeValueMemberS{Value: "IMAGE#pic"},
		"objectKey": &types.AttributeValueMemberS{Value: "images/" + a + "/pic"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	d, err = svc.Save(ctx, a, d.Version, p)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.BeginDelete(ctx, a, d); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Save(ctx, a, portfolio.Version{}, p); err != portfolio.ErrPending {
		t.Fatal("missing marker", err)
	}
	if err = svc.Delete(ctx, a, d.Version); err != nil || !deleted.Load() {
		t.Fatal("cleanup failed", err)
	}
	if _, err = db.Draft(ctx, a); err != portfolio.ErrMissing {
		t.Fatal("draft still exists", err)
	}
}

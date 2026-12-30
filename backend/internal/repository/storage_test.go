package repository

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jaedentyy/cloudfolio/backend/internal/config"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
)

func TestStorage(t *testing.T) {
	t.Setenv("AWS_CONFIG_FILE", t.TempDir()+"/config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", t.TempDir()+"/credentials")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_ENDPOINT_URL", "")
	t.Setenv("AWS_ENDPOINT_URL_S3", "")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cfg := config.Config{AWSRegion: "us-east-1", DynamoDBTableName: "cloudfolio-test"}
	s, err := NewStorage(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if s.DB.Options().Region != "us-east-1" || s.S3.Options().Region != "us-east-1" || s.InitLocalTable(ctx) == nil {
		t.Fatal("expected regional clients with local setup disabled")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		switch r.Header.Get("X-Amz-Target") {
		case "DynamoDB_20120810.CreateTable":
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"__type":"ResourceInUseException"}`))
		case "DynamoDB_20120810.DescribeTable":
			_, _ = w.Write([]byte(`{"Table":{"KeySchema":[{"AttributeName":"PK","KeyType":"HASH"},{"AttributeName":"SK","KeyType":"RANGE"}],"AttributeDefinitions":[{"AttributeName":"PK","AttributeType":"S"},{"AttributeName":"SK","AttributeType":"S"}]}}`))
		default:
			t.Error("unexpected operation")
			w.WriteHeader(400)
		}
	}))
	defer server.Close()
	cfg.DynamoDBEndpoint = server.URL
	s, err = NewStorage(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if s.S3.Options().BaseEndpoint != nil {
		t.Fatal("DynamoDB endpoint leaked into S3")
	}
	if err := s.InitLocalTable(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestTransactionConflict(t *testing.T) {
	for _, tc := range []struct {
		second string
		want   error
	}{
		{"TransactionConflict", portfolio.ErrConflict},
		{"ConditionalCheckFailed", portfolio.ErrSlug},
	} {
		t.Run(tc.second, func(t *testing.T) {
			var attempts atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				reason := "TransactionConflict"
				if attempts.Add(1) > 1 {
					reason = tc.second
				}
				w.Header().Set("Content-Type", "application/x-amz-json-1.0")
				w.WriteHeader(400)
				_, _ = fmt.Fprintf(w, `{"__type":"TransactionCanceledException","CancellationReasons":[{"Code":"None"},{"Code":"%s"}]}`, reason)
			}))
			defer server.Close()
			cfg := config.Config{AWSRegion: "us-east-1", DynamoDBEndpoint: server.URL, DynamoDBTableName: "conflicts"}
			store, err := NewStorage(t.Context(), cfg)
			if err != nil {
				t.Fatal(err)
			}
			d := portfolio.Draft{Version: portfolio.Version{ID: "d", Revision: 2}, PublishedSlug: new("ada")}
			err = store.Publish(t.Context(), "user", d, nil, nil)
			if err != tc.want || attempts.Load() != 2 {
				t.Fatalf("got %v after %d attempts", err, attempts.Load())
			}
		})
	}
}

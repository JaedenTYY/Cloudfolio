package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("PORT", "")
	t.Setenv("AWS_REGION", "")
	t.Setenv("READ_TIMEOUT_SECONDS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if cfg.AppEnv != "development" {
		t.Errorf("AppEnv = %q, want %q", cfg.AppEnv, "development")
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want %q", cfg.Port, "8080")
	}
	if cfg.AWSRegion != "us-east-1" {
		t.Errorf("AWSRegion = %q, want %q", cfg.AWSRegion, "us-east-1")
	}
	if cfg.ReadTimeout != 10*time.Second {
		t.Errorf("ReadTimeout = %v, want %v", cfg.ReadTimeout, 10*time.Second)
	}
	if cfg.Address() != ":8080" {
		t.Errorf("Address() = %q, want %q", cfg.Address(), ":8080")
	}
}

func TestLoadInvalidAppEnv(t *testing.T) {
	t.Setenv("APP_ENV", "staging")

	if _, err := Load(); err == nil {
		t.Fatal("Load() expected error for invalid APP_ENV, got nil")
	}
}

func TestLoadInvalidPort(t *testing.T) {
	t.Setenv("PORT", "99999")

	if _, err := Load(); err == nil {
		t.Fatal("Load() expected error for out-of-range PORT, got nil")
	}
}

func TestStorageSettings(t *testing.T) {
	t.Setenv("AWS_REGION", "us-east-1")
	t.Setenv("APP_ENV", "development")
	for _, endpoint := range []string{"http://example.org:8000", "http://localhost:0", "http://127.0.0.1:65536", "http://user@localhost:8000", "http://localhost:8000/path"} {
		t.Setenv("DYNAMODB_ENDPOINT", endpoint)
		if _, err := Load(); err == nil {
			t.Errorf("accepted %s", endpoint)
		}
	}
	t.Setenv("DYNAMODB_ENDPOINT", "http://127.0.0.1:18000")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_ENV", "production")
	if _, err := Load(); err == nil {
		t.Error("accepted production override")
	}
	t.Setenv("DYNAMODB_ENDPOINT", "")
	t.Setenv("AWS_REGION", "eu-west-1")
	if _, err := Load(); err == nil {
		t.Error("accepted wrong region")
	}
}

func TestFakeLoginRequiresLocalDevelopment(t *testing.T) {
	t.Setenv("FAKE_LOGIN", "true")
	t.Setenv("APP_ENV", "development")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("DYNAMODB_ENDPOINT", "")
	if _, err := Load(); err == nil {
		t.Fatal("enabled without local DB")
	}
	t.Setenv("DYNAMODB_ENDPOINT", "http://127.0.0.1:18000")
	cfg, err := Load()
	if err != nil || cfg.Address() != "127.0.0.1:"+cfg.Port {
		t.Fatal("expected loopback", err)
	}
	t.Setenv("APP_ENV", "production")
	if _, err := Load(); err == nil {
		t.Fatal("enabled in production")
	}
}

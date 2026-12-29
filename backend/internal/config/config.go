// Package config loads and validates runtime environment configuration.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	CookieSecure    bool
	InstanceID      string
	FakeLogin       bool
	AppEnv          string
	Port            string
	LogLevel        string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration

	AWSRegion         string
	DynamoDBTableName string
	DynamoDBEndpoint  string
	S3BucketName      string
}

// Load reads configuration from environment variables with safe defaults.
func Load() (Config, error) {
	readTimeoutSec, err := envInt("READ_TIMEOUT_SECONDS", 10)
	if err != nil {
		return Config{}, err
	}

	writeTimeoutSec, err := envInt("WRITE_TIMEOUT_SECONDS", 15)
	if err != nil {
		return Config{}, err
	}

	shutdownTimeoutSec, err := envInt("SHUTDOWN_TIMEOUT_SECONDS", 10)
	if err != nil {
		return Config{}, err
	}

	fake, err := strconv.ParseBool(envString("FAKE_LOGIN", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid FAKE_LOGIN: %w", err)
	}
	secure, err := strconv.ParseBool(envString("COOKIE_SECURE", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid COOKIE_SECURE: %w", err)
	}
	cfg := Config{CookieSecure: secure, InstanceID: envString("INSTANCE_ID", "laptop"), FakeLogin: fake,
		AppEnv:            strings.ToLower(envString("APP_ENV", "development")),
		Port:              envString("PORT", "8080"),
		LogLevel:          strings.ToLower(envString("LOG_LEVEL", "info")),
		ReadTimeout:       time.Duration(readTimeoutSec) * time.Second,
		WriteTimeout:      time.Duration(writeTimeoutSec) * time.Second,
		ShutdownTimeout:   time.Duration(shutdownTimeoutSec) * time.Second,
		AWSRegion:         envString("AWS_REGION", "us-east-1"),
		DynamoDBEndpoint:  envString("DYNAMODB_ENDPOINT", ""),
		DynamoDBTableName: envString("DYNAMODB_TABLE_NAME", "cloudfolio-dev"),
		S3BucketName:      envString("S3_BUCKET_NAME", "cloudfolio-assets-dev"),
	}

	if cfg.AppEnv == "production" {
		cfg.CookieSecure = true
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Address returns the TCP listen address in ":<port>" format.
func (c Config) Address() string {
	if c.FakeLogin {
		return "127.0.0.1:" + c.Port
	}
	return ":" + c.Port
}

func (c Config) validate() error {
	switch c.AppEnv {
	case "development", "test", "production":
	default:
		return fmt.Errorf("invalid APP_ENV %q: must be development, test, or production", c.AppEnv)
	}

	if c.FakeLogin && (c.AppEnv != "development" || c.DynamoDBEndpoint == "" || c.CookieSecure) {
		return fmt.Errorf("fake login requires local development with DynamoDB Local and insecure cookies")
	}
	if c.AWSRegion != "us-east-1" {
		return fmt.Errorf("AWS_REGION must be us-east-1")
	}
	if c.DynamoDBEndpoint != "" {
		u, err := url.Parse(c.DynamoDBEndpoint)
		if c.AppEnv == "production" || err != nil || u.Scheme != "http" || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost") || u.Port() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
			return fmt.Errorf("DYNAMODB_ENDPOINT requires a non-production HTTP loopback URL with a port")
		}
		if port, err := strconv.ParseUint(u.Port(), 10, 16); err != nil || port == 0 {
			return fmt.Errorf("invalid DYNAMODB_ENDPOINT port")
		}
	}
	portNum, err := strconv.Atoi(c.Port)
	if err != nil || portNum < 1 || portNum > 65535 {
		return fmt.Errorf("invalid PORT %q: must be an integer between 1 and 65535", c.Port)
	}

	if c.ReadTimeout <= 0 || c.WriteTimeout <= 0 || c.ShutdownTimeout <= 0 {
		return fmt.Errorf("timeouts must be positive durations")
	}

	return nil
}

func envString(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return 0, fmt.Errorf("invalid integer for %s: %w", key, err)
	}
	return parsed, nil
}

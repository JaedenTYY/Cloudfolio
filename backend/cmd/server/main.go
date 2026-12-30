// Command server starts the CloudFolio HTTP server.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jaedentyy/cloudfolio/backend/internal/config"
	"github.com/jaedentyy/cloudfolio/backend/internal/handler"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
	"github.com/jaedentyy/cloudfolio/backend/internal/server"
	"github.com/jaedentyy/cloudfolio/backend/internal/service"
	"github.com/jaedentyy/cloudfolio/backend/internal/web"
)

func main() {
	initLocal := flag.Bool("init-local-db", false, "create or verify the DynamoDB Local table and exit")
	flag.Parse()
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	logger := newLogger(cfg)
	slog.SetDefault(logger)

	ctx, cancelInit := context.WithTimeout(context.Background(), 10*time.Second)
	storage, err := repository.NewStorage(ctx, cfg)
	if err == nil && *initLocal {
		err = storage.InitLocalTable(ctx)
	}
	cancelInit()
	if err != nil {
		logger.Error("storage initialization failed", slog.Any("error", err))
		os.Exit(1)
	}
	if *initLocal {
		logger.Info("local table ready", "table", cfg.DynamoDBTableName)
		return
	}

	distFS, err := web.DistFS()
	if err != nil {
		logger.Error("failed to initialize embedded frontend assets", slog.Any("error", err))
		os.Exit(1)
	}

	healthRepo := repository.NewSystemHealthRepository()
	healthSvc := service.NewHealthService(healthRepo, cfg.AppEnv)
	healthHandler := handler.NewHealthHandler(healthSvc)

	router, err := server.NewRouter(server.Dependencies{
		Accounts:      handler.Accounts{Service: service.Accounts{Store: storage}},
		Images:        handler.Images{Service: service.Images{Store: storage}},
		Config:        cfg,
		Logger:        logger,
		HealthHandler: healthHandler,
		Portfolio:     handler.PortfolioHandler{Service: service.PortfolioService{Store: storage}},
		FrontendFS:    distFS,
	})
	if err != nil {
		logger.Error("failed to construct HTTP router", slog.Any("error", err))
		os.Exit(1)
	}

	httpServer := &http.Server{
		Addr:              cfg.Address(),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       75 * time.Second, // Keep connections open longer than the ALB (60s).
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("starting CloudFolio HTTP server",
			slog.String("addr", cfg.Address()),
			slog.String("env", cfg.AppEnv),
			slog.String("aws_region", cfg.AWSRegion),
			slog.Bool("embedded_frontend", web.HasBuiltAssets(distFS)),
		)
		if serveErr := httpServer.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case serveErr := <-errCh:
		logger.Error("server exited unexpectedly", slog.Any("error", serveErr))
		os.Exit(1)
	case <-sigCtx.Done():
		logger.Info("shutdown signal received; draining connections")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", slog.Any("error", err))
		os.Exit(1)
	}

	logger.Info("server stopped cleanly")
}

func newLogger(cfg config.Config) *slog.Logger {
	level := slog.LevelInfo
	switch cfg.LogLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	opts := &slog.HandlerOptions{Level: level}
	if cfg.AppEnv == "production" {
		return slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, opts))
}

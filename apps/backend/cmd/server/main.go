package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/greenbotz/android-lab/configs"
	"github.com/greenbotz/android-lab/internal/container"
	"github.com/greenbotz/android-lab/pkg/logger"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "fatal: loading config: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.Init(cfg.Server.Env)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fatal: initialising logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("starting Android Lab",
		zap.String("env", cfg.Server.Env),
		zap.String("addr", cfg.Address()),
	)

	// Ensure data directories exist before anything else touches the filesystem.
	for _, dir := range []string{
		cfg.Storage.DataDir,
		cfg.Storage.UploadsDir,
		cfg.Storage.ScreenshotDir,
		cfg.Storage.RecordingDir,
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatal("creating data directory", zap.String("dir", dir), zap.Error(err))
		}
	}

	app, err := container.Build(cfg, log)
	if err != nil {
		log.Fatal("building application container", zap.Error(err))
	}

	ctx := context.Background()

	// Seed built-in device profiles (idempotent).
	if err := app.ProfileService.SeedDefaults(ctx); err != nil {
		log.Warn("seeding default profiles failed — continuing anyway", zap.Error(err))
	} else {
		log.Info("default device profiles seeded")
	}

	// Seed built-in device replicas (idempotent).
	if err := app.DeviceService.SeedDefaults(ctx); err != nil {
		log.Warn("seeding default devices failed — continuing anyway", zap.Error(err))
	} else {
		log.Info("default devices seeded")
	}

	// Reconcile emulator states against adb (handles server restarts mid-session).
	app.EmulatorService.Reconcile(ctx)
	log.Info("emulator states reconciled")

	// Start the live metrics poller — pushes emulator.metrics WS events every 5 s.
	pollerCtx, pollerCancel := context.WithCancel(context.Background())
	app.EmulatorService.StartMetricsPoller(pollerCtx)
	log.Info("metrics poller started")

	srv := &http.Server{
		Addr:              cfg.Address(),
		Handler:           app.Router,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info("Android Lab API running",
			zap.String("api", "http://"+cfg.Address()),
			zap.String("ws", "ws://"+cfg.Address()+"/ws"),
		)
		log.Info("open your browser at http://localhost:3000")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("server listen error", zap.Error(err))
		}
	}()

	<-quit
	pollerCancel() // stop metrics poller before draining connections
	log.Info("graceful shutdown started...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(),
		time.Duration(cfg.Server.ShutdownTimeout)*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("server shutdown error", zap.Error(err))
	}
	log.Info("server stopped cleanly")
}

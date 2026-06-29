package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wordmemoo/backend/internal/config"
	"wordmemoo/backend/internal/db"
	"wordmemoo/backend/internal/httpapi"
)

func main() {
	if err := run(); err != nil {
		slog.Error("backend stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var store *db.Store
	if cfg.DatabaseURL == "" {
		slog.Warn("DATABASE_URL is not set; starting without database")
	} else {
		opened, err := db.Open(ctx, cfg.DatabaseURL)
		if err != nil {
			return err
		}
		defer opened.Close()

		if cfg.AutoMigrate {
			if err := db.RunMigrations(ctx, opened.Pool, cfg.MigrationsDir); err != nil {
				return err
			}
		}

		store = opened
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.NewRouter(store, cfg.DevUserID),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errs := make(chan error, 1)
	go func() {
		slog.Info("starting backend", "addr", server.Addr)
		errs <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errs:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

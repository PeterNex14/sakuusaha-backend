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

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PeterNex14/sakuusaha-backend/internal/health"
	"github.com/PeterNex14/sakuusaha-backend/internal/platform/config"
	"github.com/PeterNex14/sakuusaha-backend/internal/platform/db"
)

func newRouter(pinger health.Pinger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/healthz", health.Handler)
	r.Get("/readyz", health.ReadinessHandler(pinger))
	return r
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load()

	var pool *pgxpool.Pool
	if cfg.DatabaseURL != "" {
		var err error
		pool, err = db.NewPool(context.Background(), cfg.DatabaseURL)
		if err != nil {
			logger.Error("failed to connect to database", "error", err)
			os.Exit(1)
		}
		defer pool.Close()
		logger.Info("connected to postgresql")
	} else {
		logger.Warn("DATABASE_URL not set; /readyz will return 503 until configured")
	}

	var pinger health.Pinger
	if pool != nil {
		pinger = pool
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           newRouter(pinger),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("starting sakuusaha backend", "addr", srv.Addr, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server exited with error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger.Info("shutting down sakuusaha backend")
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
}

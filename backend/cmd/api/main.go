// @title       HRIS API
// @version     1.0
// @BasePath    /api
// @securityDefinitions.apikey BearerAuth
// @in          header
// @name        Authorization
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

	"hris/config"
	"hris/internal/middleware"
	"hris/internal/pkg/apperror"
	"hris/internal/pkg/response"
)

// Pemakaian:
//
//	api                 migrate up lalu jalankan server
//	api migrate up      jalankan semua migrasi
//	api migrate down    rollback satu migrasi
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if len(os.Args) == 3 && os.Args[1] == "migrate" {
		return config.Migrate(ctx, cfg.DatabaseURL, os.Args[2])
	}
	if err := config.Migrate(ctx, cfg.DatabaseURL, "up"); err != nil {
		return err
	}
	pool, err := config.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			response.Error(w, r, err)
			return
		}
		response.JSON(w, http.StatusOK, "OK", nil)
	})
	// Daftarkan route tiap modul di sini, mis. auth.Register(mux, pool, cfg).
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, r, apperror.New(http.StatusNotFound, "Endpoint tidak ditemukan"))
	})

	srv := &http.Server{
		Addr: ":" + cfg.AppPort,
		Handler: middleware.Chain(mux,
			middleware.Recover,
			middleware.Logger,
			middleware.CORS(cfg.CORSOrigins),
			middleware.RateLimit(cfg.RateLimit, cfg.RateBurst),
		),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server start", "addr", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	slog.Info("server shutdown")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

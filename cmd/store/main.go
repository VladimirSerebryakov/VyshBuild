package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"homework3/internal/store/config"
	"homework3/internal/store/handlers"
	"homework3/internal/store/repository/filesystem"
	"homework3/internal/store/repository/postgres"
	"homework3/internal/store/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	pool, err := pgxpool.New(startupCtx, "")
	if err != nil {
		cancel()
		return fmt.Errorf("создать пул PostgreSQL: %w", err)
	}
	defer pool.Close()

	err = pool.Ping(startupCtx)
	cancel()
	if err != nil {
		return fmt.Errorf("подключение к PostgreSQL: %w", err)
	}
	if err := os.MkdirAll(cfg.ArtifactsDir, 0o750); err != nil {
		return fmt.Errorf("создать каталог артефактов: %w", err)
	}

	store := &service.Service{
		Metadata: &postgres.Repository{DB: pool},
		Files:    &filesystem.Repository{Dir: cfg.ArtifactsDir},
	}
	handler := &handlers.Handler{Service: store, RequestTimeout: cfg.RequestTimeout}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /artifacts", handler.CreateArtifact)
	mux.HandleFunc("GET /artifacts/{artifact_id}", handler.GetArtifact)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      45 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()
	log.Printf("Store слушает %s", cfg.HTTPAddr)

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("HTTP-сервер Store: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			server.Close()
			return fmt.Errorf("остановка HTTP-сервера Store: %w", err)
		}
		return nil
	}
}

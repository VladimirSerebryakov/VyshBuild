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

	"homework3/internal/analyze/checker"
	"homework3/internal/analyze/clients/store"
	"homework3/internal/analyze/config"
	"homework3/internal/analyze/handlers"
	"homework3/internal/analyze/repository/postgres"
	"homework3/internal/analyze/service"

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

	client := &http.Client{
		Timeout: cfg.StoreTimeout,
		CheckRedirect: func(request *http.Request, previous []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	defer client.CloseIdleConnections()
	analysis := &service.Service{
		Repository: &postgres.Repository{DB: pool},
		Store:      &store.Client{URL: cfg.StoreURL, HTTP: client},
		Checker:    checker.Checker{},
	}
	handler := &handlers.Handler{Service: analysis, RequestTimeout: cfg.RequestTimeout}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", handler.CreateSubmission)
	mux.HandleFunc("GET /reports/{report_id}", handler.GetReport)
	mux.HandleFunc("GET /students/{student_id}/submissions", handler.ListByStudent)
	mux.HandleFunc("GET /assignments/{assignment_id}/submissions", handler.ListByAssignment)
	server := &http.Server{
		Addr: cfg.HTTPAddr, Handler: mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      45 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() { serverErrors <- server.ListenAndServe() }()
	log.Printf("Analyze слушает %s", cfg.HTTPAddr)
	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("HTTP-сервер Analyze: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			server.Close()
			return fmt.Errorf("остановка HTTP-сервера Analyze: %w", err)
		}
		return nil
	}
}

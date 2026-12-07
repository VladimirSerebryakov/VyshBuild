package main

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	analyzeclient "homework3/internal/gateway/clients/analyze"
	storeclient "homework3/internal/gateway/clients/store"
	"homework3/internal/gateway/config"
	"homework3/internal/gateway/handlers"
	"homework3/internal/gateway/service"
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
	page, err := template.ParseFiles(filepath.Join(cfg.TemplatesDir, "report.html"))
	if err != nil {
		return fmt.Errorf("прочитать шаблон отчёта: %w", err)
	}
	noRedirect := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	storeHTTP := &http.Client{Timeout: cfg.StoreTimeout, CheckRedirect: noRedirect}
	analyzeHTTP := &http.Client{Timeout: cfg.AnalyzeTimeout, CheckRedirect: noRedirect}
	defer storeHTTP.CloseIdleConnections()
	defer analyzeHTTP.CloseIdleConnections()
	gateway := &service.Service{
		Store:   &storeclient.Client{URL: cfg.StoreURL, HTTP: storeHTTP},
		Analyze: &analyzeclient.Client{URL: cfg.AnalyzeURL, HTTP: analyzeHTTP},
	}
	handler := &handlers.Handler{Service: gateway, ReportTemplate: page}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", handler.CreateSubmission)
	mux.HandleFunc("GET /reports/{report_id}", handler.GetReport)
	mux.HandleFunc("GET /reports/{report_id}/html", handler.GetReportHTML)
	mux.HandleFunc("GET /students/{student_id}/submissions", handler.ListByStudent)
	mux.HandleFunc("GET /assignments/{assignment_id}/submissions", handler.ListByAssignment)
	mux.Handle("GET /api/", http.StripPrefix("/api/", http.FileServer(http.Dir(cfg.APIDir))))
	server := &http.Server{
		Addr: cfg.HTTPAddr, Handler: mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      75 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrors := make(chan error, 1)
	go func() { serverErrors <- server.ListenAndServe() }()
	log.Printf("Gateway слушает %s", cfg.HTTPAddr)
	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("HTTP-сервер Gateway: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			server.Close()
			return fmt.Errorf("остановка HTTP-сервера Gateway: %w", err)
		}
		return nil
	}
}

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"json-storage/internal/config"
	"json-storage/internal/database"
	"json-storage/internal/handler"
	"json-storage/internal/realtime"
	"json-storage/internal/repository"
	"json-storage/internal/webui"
)

func main() {
	cfg := config.Load()
	db, err := database.Open(cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		log.Fatalf("database initialization failed: %v", err)
	}

	mux := http.NewServeMux()
	repo := repository.NewGORMRequestRepository(db)
	hub := realtime.NewHub()
	handler.NewRequestHandler(repo, cfg, hub).Register(mux)
	mux.Handle("GET /api/ws", hub)
	mux.Handle("GET /", webui.Handler())
	mux.HandleFunc("GET /api/health", handler.Health(db))

	server := &http.Server{
		Addr:         cfg.Host + ":" + cfg.Port,
		Handler:      securityHeaders(mux),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("JSON storage API listening on %s (database: %s)", server.Addr, cfg.DBDriver)
		serverErrors <- server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server failed: %v", err)
		}
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self' ws: wss:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

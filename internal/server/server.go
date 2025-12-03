package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/rhettg/urapi/internal/storage"
)

type Server struct {
	httpServer *http.Server
	store      *storage.FileStore
	logger     *slog.Logger
}

type Config struct {
	Addr        string
	StoragePath string
	Logger      *slog.Logger
}

func New(cfg Config) (*Server, error) {
	store, err := storage.NewFileStore(cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	s := &Server{
		store:  store,
		logger: cfg.Logger,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /up", s.handleHealth)
	mux.HandleFunc("PUT /", s.handlePut)

	s.httpServer = &http.Server{
		Addr:         cfg.Addr,
		Handler:      s.loggingMiddleware(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	return s, nil
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", time.Since(start),
		)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (s *Server) handlePut(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "" || path == "/" {
		http.Error(w, "resource path required", http.StatusBadRequest)
		return
	}

	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	if err := s.store.Put(path, contentType, r.Body); err != nil {
		s.logger.Error("failed to store resource", "path", path, "error", err)
		http.Error(w, "failed to store resource", http.StatusInternalServerError)
		return
	}

	s.logger.Info("stored resource", "path", path, "content_type", contentType)
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) ListenAndServe() error {
	s.logger.Info("starting server", "addr", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

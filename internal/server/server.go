package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"time"

	uragent "github.com/rhettg/urapi/internal/agent"
	"github.com/rhettg/urapi/internal/storage"
)

type Server struct {
	httpServer  *http.Server
	store       *storage.FileStore
	logger      *slog.Logger
	agentRunner *uragent.Runner
}

type Config struct {
	Addr        string
	StoragePath string
	SessionPath string
	Logger      *slog.Logger
}

func New(cfg Config) (*Server, error) {
	store, err := storage.NewFileStore(cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	s := &Server{
		store:       store,
		logger:      cfg.Logger,
		agentRunner: uragent.NewRunner(cfg.Logger, cfg.SessionPath),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /up", s.handleHealth)
	mux.HandleFunc("GET /", s.handleGet)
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
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "" || path == "/" {
		http.Error(w, "resource path required", http.StatusBadRequest)
		return
	}

	resourcePath, queryPath := s.store.FindResource(path)
	if resourcePath == "" {
		http.Error(w, "resource not found", http.StatusNotFound)
		return
	}

	reader, meta, err := s.store.Get(resourcePath)
	if err != nil {
		s.logger.Error("failed to get resource", "path", resourcePath, "error", err)
		http.Error(w, "failed to get resource", http.StatusInternalServerError)
		return
	}
	defer reader.Close()

	accept := r.Header.Get("Accept")
	if accept == "" || accept == "*/*" {
		if queryPath != "" {
			accept = "text/plain"
		} else {
			content, err := io.ReadAll(reader)
			if err != nil {
				s.logger.Error("failed to read resource", "path", resourcePath, "error", err)
				http.Error(w, "failed to read resource", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", meta.ContentType)
			w.Write(content)
			return
		}
	}

	storagePath := s.store.GetPath(resourcePath)
	absPath, err := filepath.Abs(storagePath)
	if err != nil {
		s.logger.Error("failed to get absolute path", "path", path, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	headers := make(map[string]string)
	for k, v := range r.Header {
		if len(v) > 0 {
			headers[k] = v[0]
		}
	}

	reqCtx := uragent.RequestContext{
		ResourceName: resourcePath,
		QueryPath:    queryPath,
		URLPath:      r.URL.Path,
		Method:       r.Method,
		Accept:       accept,
		ContentType:  meta.ContentType,
		Headers:      headers,
	}

	result, err := s.agentRunner.Process(r.Context(), absPath, reqCtx)
	if err != nil {
		s.logger.Error("agent processing failed", "path", path, "error", err)
		http.Error(w, "failed to process resource", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", accept)
	w.Write([]byte(result))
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
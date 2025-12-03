package server

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "server-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	srv, err := New(Config{
		Addr:        ":0",
		StoragePath: tmpDir,
		Logger:      logger,
	})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/up", nil)
	w := httptest.NewRecorder()
	srv.handleHealth(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	if w.Body.String() != "ok" {
		t.Errorf("expected body 'ok', got %s", w.Body.String())
	}
}

func TestPutResource(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "server-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	srv, err := New(Config{
		Addr:        ":0",
		StoragePath: tmpDir,
		Logger:      logger,
	})
	if err != nil {
		t.Fatal(err)
	}

	body := strings.NewReader(`{"key": "value"}`)
	req := httptest.NewRequest("PUT", "/data.json", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.handlePut(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	if !srv.store.Exists("/data.json") {
		t.Error("expected resource to be stored")
	}
}

func TestPutResourceRequiresPath(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "server-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	srv, err := New(Config{
		Addr:        ":0",
		StoragePath: tmpDir,
		Logger:      logger,
	})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("PUT", "/", nil)
	w := httptest.NewRecorder()
	srv.handlePut(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

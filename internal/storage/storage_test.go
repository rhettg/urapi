package storage

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileStore_PutAndGet(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "storage-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	store, err := NewFileStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	content := "test content"
	contentType := "text/plain"
	resourcePath := "/test/resource.txt"

	err = store.Put(resourcePath, contentType, strings.NewReader(content))
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	reader, meta, err := store.Get(resourcePath)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	defer reader.Close()

	if meta.ContentType != contentType {
		t.Errorf("expected content type %s, got %s", contentType, meta.ContentType)
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != content {
		t.Errorf("expected content %s, got %s", content, string(data))
	}
}

func TestFileStore_Exists(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "storage-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	store, err := NewFileStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	if store.Exists("/nonexistent") {
		t.Error("expected Exists to return false for nonexistent resource")
	}

	err = store.Put("/exists.txt", "text/plain", strings.NewReader("data"))
	if err != nil {
		t.Fatal(err)
	}

	if !store.Exists("/exists.txt") {
		t.Error("expected Exists to return true for existing resource")
	}
}

func TestFileStore_CreatesNestedDirectories(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "storage-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	store, err := NewFileStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	err = store.Put("/deeply/nested/path/resource.json", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	expectedPath := filepath.Join(tmpDir, "deeply", "nested", "path", "resource.json")
	if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
		t.Error("expected nested file to be created")
	}
}

package storage

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type FileStore struct {
	basePath string
}

type ResourceMetadata struct {
	ContentType string `json:"content_type"`
}

func NewFileStore(basePath string) (*FileStore, error) {
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, err
	}
	return &FileStore{basePath: basePath}, nil
}

func (fs *FileStore) Put(resourcePath, contentType string, body io.Reader) error {
	resourcePath = strings.TrimPrefix(resourcePath, "/")

	fullPath := filepath.Join(fs.basePath, resourcePath)
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	f, err := os.Create(fullPath)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := io.Copy(f, body); err != nil {
		return err
	}

	meta := ResourceMetadata{ContentType: contentType}
	metaPath := fullPath + ".meta"
	metaFile, err := os.Create(metaPath)
	if err != nil {
		return err
	}
	defer metaFile.Close()

	return json.NewEncoder(metaFile).Encode(meta)
}

func (fs *FileStore) Get(resourcePath string) (io.ReadCloser, *ResourceMetadata, error) {
	resourcePath = strings.TrimPrefix(resourcePath, "/")
	fullPath := filepath.Join(fs.basePath, resourcePath)

	f, err := os.Open(fullPath)
	if err != nil {
		return nil, nil, err
	}

	metaPath := fullPath + ".meta"
	metaFile, err := os.Open(metaPath)
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	defer metaFile.Close()

	var meta ResourceMetadata
	if err := json.NewDecoder(metaFile).Decode(&meta); err != nil {
		f.Close()
		return nil, nil, err
	}

	return f, &meta, nil
}

func (fs *FileStore) Exists(resourcePath string) bool {
	resourcePath = strings.TrimPrefix(resourcePath, "/")
	fullPath := filepath.Join(fs.basePath, resourcePath)
	_, err := os.Stat(fullPath)
	return err == nil
}

func (fs *FileStore) GetPath(resourcePath string) string {
	resourcePath = strings.TrimPrefix(resourcePath, "/")
	return filepath.Join(fs.basePath, resourcePath)
}

func (fs *FileStore) FindResource(path string) (resourcePath, queryPath string) {
	path = strings.TrimPrefix(path, "/")
	parts := strings.Split(path, "/")

	for i := len(parts); i > 0; i-- {
		candidate := strings.Join(parts[:i], "/")
		fullPath := filepath.Join(fs.basePath, candidate)
		if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
			queryPath := ""
			if i < len(parts) {
				queryPath = "/" + strings.Join(parts[i:], "/")
			}
			return "/" + candidate, queryPath
		}
	}

	return "", ""
}

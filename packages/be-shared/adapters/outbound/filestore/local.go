package filestore

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type LocalFileStore struct {
	baseDir string
}

func NewLocalFileStore(baseDir string) (*LocalFileStore, error) {
	if baseDir == "" {
		baseDir = "./data/uploads"
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, err
	}
	return &LocalFileStore{baseDir: baseDir}, nil
}

func (s *LocalFileStore) resolveSafePath(key string) (string, error) {
	clean := filepath.Clean(strings.TrimLeft(key, "/\\"))
	if strings.HasPrefix(clean, "..") {
		return "", fmt.Errorf("invalid storage key: %s", key)
	}
	return filepath.Join(s.baseDir, clean), nil
}

func (s *LocalFileStore) Save(_ context.Context, key string, r io.Reader) (int64, error) {
	fullPath, err := s.resolveSafePath(key)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return 0, err
	}
	f, err := os.Create(fullPath)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return io.Copy(f, r)
}

func (s *LocalFileStore) Open(_ context.Context, key string) (io.ReadCloser, error) {
	fullPath, err := s.resolveSafePath(key)
	if err != nil {
		return nil, err
	}
	return os.Open(fullPath)
}

func (s *LocalFileStore) Delete(_ context.Context, key string) error {
	fullPath, err := s.resolveSafePath(key)
	if err != nil {
		return err
	}
	err = os.Remove(fullPath)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

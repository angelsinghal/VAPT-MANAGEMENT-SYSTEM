package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) (*LocalStorage, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}
	return &LocalStorage{baseDir: baseDir}, nil
}

func (s *LocalStorage) SaveFile(subDir, filename string, content []byte) (string, error) {
	dir := filepath.Join(s.baseDir, subDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create subdir: %w", err)
	}
	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, content, 0o644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	return fullPath, nil
}

func (s *LocalStorage) RemoveFile(path string) error {
	return os.Remove(path)
}

func (s *LocalStorage) ResolvePath(path string) string {
	return filepath.Clean(filepath.Join(s.baseDir, path))
}

func IsAllowedExtension(name string, allowed []string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	if strings.HasPrefix(ext, ".") { ext = ext[1:] }
	for _, item := range allowed {
		if strings.EqualFold(item, ext) {
			return true
		}
	}
	return false
}

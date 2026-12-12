package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// interface type check
var _ Storage = (*LocalStorage)(nil)

type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) (*LocalStorage, error) {
	cleanBase := filepath.Clean(baseDir)
	if err := os.MkdirAll(cleanBase, 0755); err != nil {
		return nil, err
	}
	return &LocalStorage{baseDir: cleanBase}, nil
}

// safePath resolves a flat storage key (SHA-256 hex) inside baseDir and blocks traversal.
func (s *LocalStorage) safePath(key string) (string, error) {
	baseName := filepath.Base(key)
	if baseName == "." || baseName == "/" || baseName == "" || baseName != key {
		return "", errors.New("invalid storage key")
	}
	target := filepath.Join(s.baseDir, baseName)
	if !strings.HasPrefix(target, s.baseDir+string(os.PathSeparator)) {
		return "", errors.New("path traversal blocked")
	}
	return target, nil
}

// Save streams r into a temp file while hashing with SHA-256, then stores it flat under its hex hash.
func (s *LocalStorage) Save(r io.Reader) (string, int64, error) {
	out, err := os.CreateTemp(s.baseDir, "upload.*.tmp")
	if err != nil {
		return "", 0, err
	}
	tmpPath := out.Name()

	hasher := sha256.New()
	size, err := io.Copy(io.MultiWriter(out, hasher), r)
	if err != nil {
		out.Close()
		os.Remove(tmpPath)
		return "", 0, err
	}

	if err := out.Close(); err != nil {
		os.Remove(tmpPath)
		return "", 0, err
	}

	key := hex.EncodeToString(hasher.Sum(nil))
	finalPath, err := s.safePath(key)
	if err != nil {
		os.Remove(tmpPath)
		return "", 0, err
	}

	// Deduplicate: if the exact content hash already exists on disk, drop the temp file.
	if _, err := os.Stat(finalPath); err == nil {
		os.Remove(tmpPath)
		return key, size, nil
	}

	if err := os.Rename(tmpPath, finalPath); err != nil {
		os.Remove(tmpPath)
		return "", 0, err
	}
	return key, size, nil
}

// Open returns an io.ReadCloser for streaming downloads by storage key. Caller must Close() it.
func (s *LocalStorage) Open(key string) (io.ReadCloser, error) {
	target, err := s.safePath(key)
	if err != nil {
		return nil, err
	}
	return os.Open(target)
}

// Delete removes a blob from disk by storage key.
func (s *LocalStorage) Delete(key string) error {
	target, err := s.safePath(key)
	if err != nil {
		return err
	}
	return os.Remove(target)
}

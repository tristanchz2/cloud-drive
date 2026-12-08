package storage

import (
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

// safePath resolves a filename inside baseDir and blocks "../" directory traversal.
func (s *LocalStorage) safePath(filename string) (string, error) {
	baseName := filepath.Base(filename)
	if baseName == "." || baseName == "/" || baseName == "" {
		return "", errors.New("invalid filename")
	}
	target := filepath.Join(s.baseDir, baseName)
	if !strings.HasPrefix(target, s.baseDir+string(os.PathSeparator)) {
		return "", errors.New("path traversal blocked")
	}
	return target, nil
}

// List returns metadata for all completed files (ignoring hidden/temp files).
func (s *LocalStorage) List() ([]FileInfo, error) {
	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		return nil, err
	}

	files := make([]FileInfo, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".tmp") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, FileInfo{
			Name:       info.Name(),
			Size:       info.Size(),
			ModifiedAt: info.ModTime(),
		})
	}
	return files, nil
}

// Save streams data from r into a temporary file, then renames it atomically.
func (s *LocalStorage) Save(filename string, r io.Reader) error {
	finalPath, err := s.safePath(filename)
	if err != nil {
		return err
	}

	out, err := os.CreateTemp(s.baseDir, filepath.Base(finalPath)+".*.tmp")
	if err != nil {
		return err
	}
	tmpPath := out.Name()

	// Copy streams in 32KB chunks—safe for large files on 1GB RAM
	if _, err := io.Copy(out, r); err != nil {
		out.Close()
		os.Remove(tmpPath)
		return err
	}

	if err := out.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}

	if err := os.Rename(tmpPath, finalPath); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
}

// Open returns an io.ReadCloser for streaming downloads. Caller must Close() it.
func (s *LocalStorage) Open(filename string) (io.ReadCloser, error) {
	target, err := s.safePath(filename)
	if err != nil {
		return nil, err
	}
	return os.Open(target)
}

// Delete removes a file from disk.
func (s *LocalStorage) Delete(filename string) error {
	target, err := s.safePath(filename)
	if err != nil {
		return err
	}
	return os.Remove(target)
}
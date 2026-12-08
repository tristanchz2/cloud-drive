package storage

import (
	"io"
	"time"
)

type FileInfo struct {
    Name       string    `json:"name"`
    Size       int64     `json:"size"`
    ModifiedAt time.Time `json:"modified_at"`
}

type Storage interface {
    List() ([]FileInfo, error)
    Save(filename string, r io.Reader) error
    Open(filename string) (io.ReadCloser, error)
    Delete(filename string) error
}
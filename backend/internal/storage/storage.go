package storage

import "io"

type Storage interface {
	Save(r io.Reader) (key string, size int64, err error)
	Open(key string) (io.ReadCloser, error)
	Delete(key string) error
}

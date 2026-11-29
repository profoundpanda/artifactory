// Package blob defines content-addressed file storage keyed by sha256.
package blob

import (
	"context"
	"errors"
	"io"
	"regexp"
	"time"
)

var (
	ErrNotFound     = errors.New("blob not found")
	ErrHashMismatch = errors.New("content does not match its hash")
)

var hashPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func ValidHash(h string) bool { return hashPattern.MatchString(h) }

type Store interface {
	// Put stores r under hash, verifying the content matches before it becomes visible.
	Put(ctx context.Context, hash string, r io.Reader) (int64, error)
	Open(ctx context.Context, hash string) (io.ReadSeekCloser, int64, error)
	Exists(ctx context.Context, hash string) (bool, error)
	Delete(ctx context.Context, hash string) error
	Walk(ctx context.Context, fn func(hash string) error) error
	// ModTime reports when a blob was stored, so collection can skip fresh uploads.
	ModTime(ctx context.Context, hash string) (time.Time, error)
}

// Package backup copies the metadata database, every artifact's data and all
// blobs to a target outside the data disk, and restores them.
package backup

import (
	"context"
	"errors"
	"io"
)

var ErrNotFound = errors.New("not found in backup target")

// Target is where backups are stored: a local directory or an S3-compatible bucket.
type Target interface {
	Put(ctx context.Context, key string, r io.ReadSeeker, size int64) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Exists(ctx context.Context, key string) (bool, error)
	List(ctx context.Context, prefix string) ([]string, error)
	Delete(ctx context.Context, key string) error
}

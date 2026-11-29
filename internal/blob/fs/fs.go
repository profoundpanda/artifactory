// Package fs stores blobs as files on local disk, sharded by hash prefix.
package fs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"time"

	"github.com/profoundpanda/postview-oss/internal/blob"
)

type Store struct{ root string }

var _ blob.Store = (*Store)(nil)

func New(root string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(root, "tmp"), 0o750); err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}

func (s *Store) path(hash string) string { return filepath.Join(s.root, hash[:2], hash) }

func (s *Store) Put(ctx context.Context, hash string, r io.Reader) (int64, error) {
	if !blob.ValidHash(hash) {
		return 0, blob.ErrHashMismatch
	}
	tmp, err := os.CreateTemp(filepath.Join(s.root, "tmp"), "upload-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), r)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return 0, err
	}
	if hex.EncodeToString(h.Sum(nil)) != hash {
		return 0, blob.ErrHashMismatch
	}
	dest := s.path(hash)
	if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
		return 0, err
	}
	return n, os.Rename(tmp.Name(), dest)
}

func (s *Store) Open(_ context.Context, hash string) (io.ReadSeekCloser, int64, error) {
	if !blob.ValidHash(hash) {
		return nil, 0, blob.ErrNotFound
	}
	f, err := os.Open(s.path(hash))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, blob.ErrNotFound
	}
	if err != nil {
		return nil, 0, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, err
	}
	return f, info.Size(), nil
}

func (s *Store) Exists(_ context.Context, hash string) (bool, error) {
	if !blob.ValidHash(hash) {
		return false, nil
	}
	_, err := os.Stat(s.path(hash))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) Delete(_ context.Context, hash string) error {
	if !blob.ValidHash(hash) {
		return nil
	}
	err := os.Remove(s.path(hash))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (s *Store) Walk(ctx context.Context, fn func(hash string) error) error {
	return filepath.WalkDir(s.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			if d.Name() == "tmp" {
				return filepath.SkipDir
			}
			return nil
		}
		if blob.ValidHash(d.Name()) {
			return fn(d.Name())
		}
		return nil
	})
}

func (s *Store) ModTime(_ context.Context, hash string) (time.Time, error) {
	if !blob.ValidHash(hash) {
		return time.Time{}, blob.ErrNotFound
	}
	info, err := os.Stat(s.path(hash))
	if errors.Is(err, fs.ErrNotExist) {
		return time.Time{}, blob.ErrNotFound
	}
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}

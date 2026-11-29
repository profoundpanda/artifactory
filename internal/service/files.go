package service

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/profoundpanda/postview-oss/internal/access"
	"github.com/profoundpanda/postview-oss/internal/artifact"
	"github.com/profoundpanda/postview-oss/internal/blob"
	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store"
)

const (
	maxFiles        = 10000
	maxReadBytes    = 64 << 20
	maxArchiveBytes = 1 << 30
)

type blobSource struct{ blobs blob.Store }

func (b blobSource) Read(ctx context.Context, hash string) ([]byte, error) {
	r, _, err := b.blobs.Open(ctx, hash)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, maxReadBytes))
}

// prepareFiles validates an upload: clean paths, no duplicates, every blob
// present, archives expanded and a shared top-level folder removed.
func (s *Artifacts) prepareFiles(ctx context.Context, in []artifact.File) ([]artifact.File, error) {
	if len(in) == 0 {
		return nil, domain.NewError(domain.ErrInvalid, "nothing to publish: include at least one file")
	}
	if len(in) > maxFiles {
		return nil, domain.NewError(domain.ErrTooLarge, fmt.Sprintf("too many files (limit %d)", maxFiles))
	}
	seen := map[string]bool{}
	out := make([]artifact.File, 0, len(in))
	for _, f := range in {
		p, err := artifact.CleanPath(f.Path)
		if err != nil {
			return nil, err
		}
		if seen[p] {
			return nil, domain.NewError(domain.ErrInvalid, "duplicate file path "+p)
		}
		seen[p] = true
		ok, err := s.blobs.Exists(ctx, f.Hash)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, domain.NewError(domain.ErrInvalid, "file "+p+" hasn't been uploaded yet")
		}
		out = append(out, artifact.File{Path: p, Hash: f.Hash, Size: f.Size})
	}
	if len(out) == 1 && strings.HasSuffix(strings.ToLower(out[0].Path), ".zip") {
		expanded, err := s.expandZip(ctx, out[0])
		if err != nil {
			return nil, err
		}
		out = expanded
	}
	out = artifact.StripCommonDir(out)
	artifact.SortFiles(out)
	return out, nil
}

func (s *Artifacts) expandZip(ctx context.Context, f artifact.File) ([]artifact.File, error) {
	r, size, err := s.blobs.Open(ctx, f.Hash)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	ra, ok := r.(io.ReaderAt)
	if !ok {
		data, err := io.ReadAll(io.LimitReader(r, maxArchiveBytes))
		if err != nil {
			return nil, err
		}
		ra, size = bytes.NewReader(data), int64(len(data))
	}
	zr, err := zip.NewReader(ra, size)
	if err != nil {
		return nil, domain.NewError(domain.ErrInvalid, "the .zip file could not be read")
	}
	var out []artifact.File
	var total int64
	for _, entry := range zr.File {
		if entry.FileInfo().IsDir() || strings.HasPrefix(entry.Name, "__MACOSX/") || strings.HasSuffix(entry.Name, ".DS_Store") {
			continue
		}
		if len(out) >= maxFiles {
			return nil, domain.NewError(domain.ErrTooLarge, fmt.Sprintf("the archive has more than %d files", maxFiles))
		}
		p, err := artifact.CleanPath(entry.Name)
		if err != nil {
			return nil, err
		}
		rc, err := entry.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, maxReadBytes+1))
		rc.Close()
		if err != nil {
			return nil, err
		}
		if len(data) > maxReadBytes {
			return nil, domain.NewError(domain.ErrTooLarge, p+" is larger than 64 MB")
		}
		if total += int64(len(data)); total > maxArchiveBytes {
			return nil, domain.NewError(domain.ErrTooLarge, "the archive expands to more than 1 GB")
		}
		hash, err := s.putBytes(ctx, data)
		if err != nil {
			return nil, err
		}
		out = append(out, artifact.File{Path: p, Hash: hash, Size: int64(len(data))})
	}
	if len(out) == 0 {
		return nil, domain.NewError(domain.ErrInvalid, "the .zip file is empty")
	}
	return out, nil
}

func (s *Artifacts) putBytes(ctx context.Context, data []byte) (string, error) {
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	if ok, err := s.blobs.Exists(ctx, hash); err != nil || ok {
		return hash, err
	}
	_, err := s.blobs.Put(ctx, hash, bytes.NewReader(data))
	return hash, err
}

// storeOutput persists generated files and returns the served manifest.
func (s *Artifacts) storeOutput(ctx context.Context, out *artifact.Output) (domain.Manifest, []store.BlobRef, error) {
	manifest := domain.Manifest{}
	var refs []store.BlobRef
	for _, f := range out.Kept {
		manifest[f.Path] = f.Hash
		refs = append(refs, store.BlobRef{Hash: f.Hash, Size: f.Size})
	}
	for p, data := range out.Generated {
		hash, err := s.putBytes(ctx, data)
		if err != nil {
			return nil, nil, err
		}
		manifest[p] = hash
		refs = append(refs, store.BlobRef{Hash: hash, Size: int64(len(data))})
	}
	return manifest, refs, nil
}

// StoreBytes stores content supplied inline (for example by an MCP tool call)
// and returns it as an upload file.
func (s *Artifacts) StoreBytes(ctx context.Context, p access.Principal, path string, data []byte) (artifact.File, error) {
	if !p.Authenticated() {
		return artifact.File{}, domain.ErrUnauthorized
	}
	if err := s.checkWritable(); err != nil {
		return artifact.File{}, err
	}
	hash, err := s.putBytes(ctx, data)
	if err != nil {
		return artifact.File{}, err
	}
	return artifact.File{Path: path, Hash: hash, Size: int64(len(data))}, nil
}

// CollectGarbage deletes blobs no artifact references any more. Blobs younger
// than grace are kept because they may belong to a publish in progress.
func (s *Artifacts) CollectGarbage(ctx context.Context, grace time.Duration) (int, error) {
	var stale []string
	err := s.blobs.Walk(ctx, func(hash string) error {
		used, err := s.store.BlobReferenced(ctx, hash)
		if err != nil || used {
			return err
		}
		if mod, err := s.blobs.ModTime(ctx, hash); err == nil && time.Since(mod) > grace {
			stale = append(stale, hash)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	for _, h := range stale {
		if err := s.blobs.Delete(ctx, h); err != nil {
			return 0, err
		}
	}
	return len(stale), nil
}

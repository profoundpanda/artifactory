package backup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/profoundpanda/postview-oss/internal/blob"
)

// Layout in a target:
//
//	snapshots/<id>/manifest.json
//	snapshots/<id>/meta.db
//	snapshots/<id>/apps/<artifact-id>.db
//	blobs/<sha256>            shared by every snapshot; uploaded once
type Manifest struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	Version   string    `json:"version"`
	Apps      []string  `json:"apps"`
	Blobs     int       `json:"blobs"`
	NewBlobs  int       `json:"newBlobs"`
}

type MetaSource interface {
	Snapshot(ctx context.Context, path string) error
}

type AppSource interface {
	Artifacts() ([]string, error)
	Backup(ctx context.Context, artifactID, dest string) (bool, error)
}

type Sources struct {
	Meta    MetaSource
	Apps    AppSource
	Blobs   blob.Store
	TempDir string
	Version string
}

// Run takes a snapshot and then deletes the oldest snapshots beyond retain.
func Run(ctx context.Context, src Sources, t Target, retain int) (*Manifest, error) {
	m := &Manifest{ID: time.Now().UTC().Format("20060102T150405Z"), CreatedAt: time.Now().UTC(), Version: src.Version, Apps: []string{}}
	tmp, err := os.MkdirTemp(src.TempDir, "backup-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	prefix := "snapshots/" + m.ID + "/"

	if err := uploadSnapshot(ctx, t, filepath.Join(tmp, "meta.db"), prefix+"meta.db", src.Meta.Snapshot); err != nil {
		return nil, fmt.Errorf("metadata: %w", err)
	}
	apps, err := src.Apps.Artifacts()
	if err != nil {
		return nil, err
	}
	for _, id := range apps {
		local := filepath.Join(tmp, id+".db")
		ok, err := src.Apps.Backup(ctx, id, local)
		if err != nil {
			return nil, fmt.Errorf("app data %s: %w", id, err)
		}
		if !ok {
			continue
		}
		if err := putFile(ctx, t, local, prefix+"apps/"+id+".db"); err != nil {
			return nil, err
		}
		m.Apps = append(m.Apps, id)
	}
	if m.Blobs, m.NewBlobs, err = copyBlobs(ctx, src.Blobs, t); err != nil {
		return nil, fmt.Errorf("files: %w", err)
	}
	manifest, _ := json.MarshalIndent(m, "", "  ")
	if err := t.Put(ctx, prefix+"manifest.json", bytes.NewReader(manifest), int64(len(manifest))); err != nil {
		return nil, err
	}
	return m, prune(ctx, t, retain)
}

func uploadSnapshot(ctx context.Context, t Target, local, key string, snapshot func(context.Context, string) error) error {
	if err := snapshot(ctx, local); err != nil {
		return err
	}
	return putFile(ctx, t, local, key)
}

func putFile(ctx context.Context, t Target, local, key string) error {
	f, err := os.Open(local)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	return t.Put(ctx, key, f, info.Size())
}

func copyBlobs(ctx context.Context, blobs blob.Store, t Target) (total, uploaded int, err error) {
	existing, err := t.List(ctx, "blobs/")
	if err != nil {
		return 0, 0, err
	}
	have := map[string]bool{}
	for _, k := range existing {
		have[path.Base(k)] = true
	}
	err = blobs.Walk(ctx, func(hash string) error {
		total++
		if have[hash] {
			return nil
		}
		r, size, err := blobs.Open(ctx, hash)
		if err != nil {
			return err
		}
		defer r.Close()
		if err := t.Put(ctx, "blobs/"+hash, r, size); err != nil {
			return err
		}
		uploaded++
		return nil
	})
	return total, uploaded, err
}

// Snapshots lists snapshot IDs, oldest first.
func Snapshots(ctx context.Context, t Target) ([]string, error) {
	keys, err := t.List(ctx, "snapshots/")
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, k := range keys {
		if id, ok := strings.CutSuffix(strings.TrimPrefix(k, "snapshots/"), "/manifest.json"); ok {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids, nil
}

func prune(ctx context.Context, t Target, retain int) error {
	if retain <= 0 {
		return nil
	}
	ids, err := Snapshots(ctx, t)
	if err != nil || len(ids) <= retain {
		return err
	}
	for _, id := range ids[:len(ids)-retain] {
		keys, err := t.List(ctx, "snapshots/"+id+"/")
		if err != nil {
			return err
		}
		sort.Slice(keys, func(i, j int) bool {
			return !strings.HasSuffix(keys[i], "manifest.json") && strings.HasSuffix(keys[j], "manifest.json")
		})
		for _, k := range keys {
			if err := t.Delete(ctx, k); err != nil {
				return err
			}
		}
	}
	return nil
}

// Restore writes a snapshot into an empty data directory. The latest snapshot
// is used when id is empty.
func Restore(ctx context.Context, t Target, id, dataDir string, blobs blob.Store) (*Manifest, error) {
	if id == "" {
		ids, err := Snapshots(ctx, t)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return nil, fmt.Errorf("no snapshots found in the backup target")
		}
		id = ids[len(ids)-1]
	}
	prefix := "snapshots/" + id + "/"
	r, err := t.Get(ctx, prefix+"manifest.json")
	if err != nil {
		return nil, fmt.Errorf("snapshot %s: %w", id, err)
	}
	var m Manifest
	err = json.NewDecoder(r).Decode(&m)
	r.Close()
	if err != nil {
		return nil, err
	}
	if err := download(ctx, t, prefix+"meta.db", filepath.Join(dataDir, "meta.db")); err != nil {
		return nil, err
	}
	for _, app := range m.Apps {
		if err := download(ctx, t, prefix+"apps/"+app+".db", filepath.Join(dataDir, "apps", app, "app.db")); err != nil {
			return nil, err
		}
	}
	keys, err := t.List(ctx, "blobs/")
	if err != nil {
		return nil, err
	}
	for _, k := range keys {
		hash := path.Base(k)
		if ok, _ := blobs.Exists(ctx, hash); ok {
			continue
		}
		r, err := t.Get(ctx, k)
		if err != nil {
			return nil, err
		}
		_, err = blobs.Put(ctx, hash, r)
		r.Close()
		if err != nil {
			return nil, fmt.Errorf("file %s: %w", hash, err)
		}
	}
	return &m, nil
}

func download(ctx context.Context, t Target, key, dest string) error {
	if _, err := os.Stat(dest); err == nil {
		return fmt.Errorf("%s already exists; restore into an empty data directory", dest)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
		return err
	}
	r, err := t.Get(ctx, key)
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	defer r.Close()
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Package appdata gives every artifact its own small database of JSON document
// collections. Each write appends to a change log and updates the current
// state in one transaction; browsers load the current state and then follow
// the change log, so reads never replay history.
package appdata

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/profoundpanda/postview-oss/internal/sqlitex"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

var artifactIDPattern = regexp.MustCompile(`^[0-9a-f-]{8,64}$`)

type Limits struct {
	MaxBytes          int64
	DocsPerCollection int
	DocBytes          int
	ChangeRetention   time.Duration
	ChangesKept       int
}

type Engine struct {
	dir    string
	limits func(ctx context.Context) Limits
	hub    *Hub

	mu   sync.Mutex
	open map[string]*handle
}

type handle struct {
	db       *sql.DB
	lastUsed time.Time
	writes   int
}

func NewEngine(dir string, limits func(ctx context.Context) Limits) (*Engine, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	return &Engine{dir: dir, limits: limits, hub: NewHub(), open: map[string]*handle{}}, nil
}

func (e *Engine) Hub() *Hub { return e.hub }

func (e *Engine) path(artifactID string) string { return filepath.Join(e.dir, artifactID, "app.db") }

func (e *Engine) db(ctx context.Context, artifactID string) (*sql.DB, error) {
	if !artifactIDPattern.MatchString(artifactID) {
		return nil, errors.New("invalid artifact id")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if h, ok := e.open[artifactID]; ok {
		h.lastUsed = time.Now()
		return h.db, nil
	}
	if err := os.MkdirAll(filepath.Dir(e.path(artifactID)), 0o750); err != nil {
		return nil, err
	}
	db, err := sqlitex.Open(e.path(artifactID))
	if err != nil {
		return nil, err
	}
	sub, _ := fs.Sub(migrationFiles, "migrations")
	if err := sqlitex.Migrate(ctx, db, sub); err != nil {
		db.Close()
		return nil, err
	}
	e.open[artifactID] = &handle{db: db, lastUsed: time.Now()}
	return db, nil
}

// exists avoids creating a database just to read from one that was never written.
func (e *Engine) exists(artifactID string) bool {
	e.mu.Lock()
	_, ok := e.open[artifactID]
	e.mu.Unlock()
	if ok {
		return true
	}
	_, err := os.Stat(e.path(artifactID))
	return err == nil
}

// CloseIdle checkpoints and closes databases unused for longer than idle.
func (e *Engine) CloseIdle(ctx context.Context, idle time.Duration) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	var errs []error
	for id, h := range e.open {
		if time.Since(h.lastUsed) > idle {
			errs = append(errs, sqlitex.Checkpoint(ctx, h.db), h.db.Close())
			delete(e.open, id)
		}
	}
	return errors.Join(errs...)
}

func (e *Engine) Close() error { return e.CloseIdle(context.Background(), -1) }

// Delete removes an artifact's database for good.
func (e *Engine) Delete(_ context.Context, artifactID string) error {
	if !artifactIDPattern.MatchString(artifactID) {
		return errors.New("invalid artifact id")
	}
	e.mu.Lock()
	if h, ok := e.open[artifactID]; ok {
		h.db.Close()
		delete(e.open, artifactID)
	}
	e.mu.Unlock()
	return os.RemoveAll(filepath.Join(e.dir, artifactID))
}

// Backup writes a consistent copy of an artifact's database to dest. It
// reports false when the artifact has no data.
func (e *Engine) Backup(ctx context.Context, artifactID, dest string) (bool, error) {
	if !e.exists(artifactID) {
		return false, nil
	}
	db, err := e.db(ctx, artifactID)
	if err != nil {
		return false, err
	}
	return true, sqlitex.VacuumInto(ctx, db, dest)
}

// Artifacts lists artifact IDs that have a database.
func (e *Engine) Artifacts() ([]string, error) {
	entries, err := os.ReadDir(e.dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, ent := range entries {
		if ent.IsDir() && artifactIDPattern.MatchString(ent.Name()) {
			if _, err := os.Stat(e.path(ent.Name())); err == nil {
				out = append(out, ent.Name())
			}
		}
	}
	return out, nil
}

func (e *Engine) SizeBytes(artifactID string) int64 {
	var total int64
	for _, suffix := range []string{"", "-wal"} {
		if info, err := os.Stat(e.path(artifactID) + suffix); err == nil {
			total += info.Size()
		}
	}
	return total
}

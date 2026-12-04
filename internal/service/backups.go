package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/profoundpanda/postview/internal/backup"
	"github.com/profoundpanda/postview/internal/domain"
	"github.com/profoundpanda/postview/internal/settings"
	"github.com/profoundpanda/postview/internal/store"
)

const backupStatusKey = "backup_status"

type BackupStatus struct {
	Running    bool       `json:"running"`
	LastRun    *time.Time `json:"lastRun,omitempty"`
	OK         bool       `json:"ok"`
	Error      string     `json:"error,omitempty"`
	Snapshot   string     `json:"snapshot,omitempty"`
	DurationMS int64      `json:"durationMs,omitempty"`
	NewFiles   int        `json:"newFiles,omitempty"`
}

type Backups struct {
	settings *settings.Service
	store    store.Settings
	sources  backup.Sources
	audit    *Auditor

	mu      sync.Mutex
	running bool
}

func NewBackups(s *settings.Service, st store.Settings, sources backup.Sources, audit *Auditor) *Backups {
	return &Backups{settings: s, store: st, sources: sources, audit: audit}
}

// TargetFor builds the configured backup target.
func TargetFor(t settings.BackupTarget) (backup.Target, error) {
	switch t.Kind {
	case "dir", "":
		return backup.NewDir(t.Path)
	case "s3":
		if t.Bucket == "" {
			return nil, domain.NewError(domain.ErrInvalid, "S3 backups need a bucket")
		}
		if t.AccessKeyID == "" || t.SecretAccessKey == "" {
			return nil, domain.NewError(domain.ErrInvalid, "S3 backups need POSTVIEW_S3_ACCESS_KEY_ID and POSTVIEW_S3_SECRET_ACCESS_KEY set in the server's environment")
		}
		return &backup.S3{Endpoint: t.Endpoint, Region: t.Region, Bucket: t.Bucket, Prefix: t.Prefix, AccessKey: t.AccessKeyID, SecretKey: t.SecretAccessKey, PathStyle: t.PathStyle}, nil
	}
	return nil, domain.NewError(domain.ErrInvalid, `backup target kind must be "dir" or "s3"`)
}

func (s *Backups) Status(ctx context.Context) BackupStatus {
	var st BackupStatus
	if raw, ok, _ := s.store.GetSetting(ctx, backupStatusKey); ok {
		json.Unmarshal([]byte(raw), &st)
	}
	s.mu.Lock()
	st.Running = s.running
	s.mu.Unlock()
	return st
}

// Start runs a backup in the background unless one is already running.
func (s *Backups) Start(actor *domain.User) error {
	if actor != nil && !actor.IsAdmin() {
		return domain.ErrForbidden
	}
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return domain.NewError(domain.ErrConflict, "a backup is already running")
	}
	s.running = true
	s.mu.Unlock()
	go func() {
		ctx := context.Background()
		err := s.run(ctx)
		if actor != nil {
			s.audit.Record(ctx, actor, "backup.run", "backup", "", map[string]any{"ok": err == nil})
		}
	}()
	return nil
}

func (s *Backups) run(ctx context.Context) error {
	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()
	started := time.Now()
	cfg, err := s.settings.Get(ctx)
	if err != nil {
		return err
	}
	status := BackupStatus{LastRun: &started}
	target, err := TargetFor(cfg.Backup.Target)
	var m *backup.Manifest
	if err == nil {
		m, err = backup.Run(ctx, s.sources, target, cfg.Backup.Retain)
	}
	status.DurationMS = time.Since(started).Milliseconds()
	if err != nil {
		status.Error = err.Error()
		slog.Error("backup failed", "err", err)
	} else {
		status.OK, status.Snapshot, status.NewFiles = true, m.ID, m.NewBlobs
		slog.Info("backup finished", "snapshot", m.ID, "apps", len(m.Apps), "new_files", m.NewBlobs, "ms", status.DurationMS)
	}
	raw, _ := json.Marshal(status)
	s.store.SetSetting(ctx, backupStatusKey, string(raw))
	return err
}

// RunIfDue starts a scheduled backup when one is due.
func (s *Backups) RunIfDue(ctx context.Context) error {
	cfg, err := s.settings.Get(ctx)
	if err != nil || !cfg.Backup.Enabled {
		return err
	}
	interval := time.Duration(max(cfg.Backup.IntervalHours, 1)) * time.Hour
	if last := s.Status(ctx).LastRun; last != nil && time.Since(*last) < interval {
		return nil
	}
	err = s.Start(nil)
	if errors.Is(err, domain.ErrConflict) {
		return nil
	}
	return err
}

func (s *Backups) Snapshots(ctx context.Context, actor *domain.User) ([]string, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	cfg, err := s.settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	target, err := TargetFor(cfg.Backup.Target)
	if err != nil {
		return nil, err
	}
	ids, err := backup.Snapshots(ctx, target)
	if err != nil {
		return nil, domain.NewError(domain.ErrInvalid, "couldn't read the backup target: "+strings.TrimSpace(err.Error()))
	}
	if ids == nil {
		ids = []string{}
	}
	return ids, nil
}

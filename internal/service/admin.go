package service

import (
	"context"
	"slices"

	"github.com/profoundpanda/postview-oss/internal/access"
	"github.com/profoundpanda/postview-oss/internal/diskguard"
	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/settings"
	"github.com/profoundpanda/postview-oss/internal/store"
)

type Admin struct {
	store     store.Store
	settings  *settings.Service
	artifacts *Artifacts
	data      *Data
	backups   *Backups
	disk      *diskguard.Guard
	audit     *Auditor
	features  Features
}

// Features describes how the server was started, for the admin overview.
type Features struct {
	Version      string `json:"version"`
	DevLogin     bool   `json:"devLogin"`
	DeckPreviews bool   `json:"deckPreviews"`
	DataDir      string `json:"dataDir"`
}

func NewAdmin(st store.Store, s *settings.Service, a *Artifacts, d *Data, b *Backups, disk *diskguard.Guard, audit *Auditor, f Features) *Admin {
	return &Admin{store: st, settings: s, artifacts: a, data: d, backups: b, disk: disk, audit: audit, features: f}
}

type Overview struct {
	Features
	Users     int             `json:"users"`
	Artifacts int             `json:"artifacts"`
	Trashed   int             `json:"trashed"`
	Disk      diskguard.Usage `json:"disk"`
	Backup    BackupStatus    `json:"backup"`
	BackupsOn bool            `json:"backupsEnabled"`
}

func (s *Admin) Overview(ctx context.Context, actor *domain.User) (*Overview, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	users, err := s.store.CountUsers(ctx)
	if err != nil {
		return nil, err
	}
	live, err := s.store.ListArtifacts(ctx, store.ArtifactFilter{})
	if err != nil {
		return nil, err
	}
	trashed, err := s.store.ListArtifacts(ctx, store.ArtifactFilter{OnlyDeleted: true})
	if err != nil {
		return nil, err
	}
	cfg, err := s.settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	return &Overview{Features: s.features, Users: users, Artifacts: len(live), Trashed: len(trashed), Disk: s.disk.Usage(), Backup: s.backups.Status(ctx), BackupsOn: cfg.Backup.Enabled}, nil
}

// SettingsView is settings as shown to admins: secrets are reported as set or
// not, never returned.
type SettingsView struct {
	settings.Settings
	GoogleSecretSet bool `json:"googleSecretSet"`
	GoogleFromEnv   bool `json:"googleFromEnv"`
	BackupSecretSet bool `json:"backupSecretSet"`
}

func (s *Admin) Settings(ctx context.Context, actor *domain.User) (*SettingsView, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	cfg, err := s.settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	return redact(cfg, s.settings.GoogleFromEnv()), nil
}

func redact(cfg settings.Settings, googleFromEnv bool) *SettingsView {
	v := &SettingsView{Settings: cfg, GoogleSecretSet: cfg.Google.ClientSecret != "", GoogleFromEnv: googleFromEnv, BackupSecretSet: cfg.Backup.Target.SecretAccessKey != ""}
	v.Google.ClientSecret = ""
	v.Backup.Target.SecretAccessKey = ""
	return v
}

// SettingsPatch updates only the sections that are present. Empty secrets keep
// their current value.
type SettingsPatch struct {
	Google         *settings.Google    `json:"google,omitempty"`
	AllowedDomains *[]string           `json:"allowedDomains,omitempty"`
	DefaultAccess  *domain.AccessLevel `json:"defaultAccess,omitempty"`
	SessionDays    *int                `json:"sessionDays,omitempty"`
	Limits         *settings.Limits    `json:"limits,omitempty"`
	Backup         *settings.Backup    `json:"backup,omitempty"`
}

func (s *Admin) UpdateSettings(ctx context.Context, actor *domain.User, p SettingsPatch) (*SettingsView, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	cfg, err := s.settings.Update(ctx, func(cfg *settings.Settings) error {
		if p.Google != nil {
			cfg.Google.ClientID = p.Google.ClientID
			if p.Google.ClientSecret != "" {
				cfg.Google.ClientSecret = p.Google.ClientSecret
			}
		}
		if p.AllowedDomains != nil {
			domains, err := NormalizeDomains(*p.AllowedDomains)
			if err != nil {
				return err
			}
			cfg.AllowedDomains = domains
		}
		if p.DefaultAccess != nil {
			if !p.DefaultAccess.Valid() || *p.DefaultAccess == domain.AccessPublicPassword {
				return domain.NewError(domain.ErrInvalid, "the default access must be private, internal_view, internal_write or public")
			}
			cfg.DefaultAccess = *p.DefaultAccess
		}
		if p.SessionDays != nil {
			if *p.SessionDays < 1 || *p.SessionDays > 365 {
				return domain.NewError(domain.ErrInvalid, "sessions must last between 1 and 365 days")
			}
			cfg.SessionDays = *p.SessionDays
		}
		if p.Limits != nil {
			l := *p.Limits
			if l.MaxUploadMB < 1 || l.DataMBPerArtifact < 1 || l.DocsPerCollection < 1 || l.DocKB < 1 || l.WritesPerSecond < 1 {
				return domain.NewError(domain.ErrInvalid, "limits must be positive numbers")
			}
			cfg.Limits = l
		}
		if p.Backup != nil {
			b := *p.Backup
			if b.Target.SecretAccessKey == "" {
				b.Target.SecretAccessKey = cfg.Backup.Target.SecretAccessKey
			}
			if b.IntervalHours < 1 || b.Retain < 1 {
				return domain.NewError(domain.ErrInvalid, "backup interval and retention must be at least 1")
			}
			if _, err := TargetFor(b.Target); err != nil {
				return err
			}
			cfg.Backup = b
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sections := []string{}
	for name, set := range map[string]bool{"google": p.Google != nil, "allowedDomains": p.AllowedDomains != nil, "defaultAccess": p.DefaultAccess != nil, "sessionDays": p.SessionDays != nil, "limits": p.Limits != nil, "backup": p.Backup != nil} {
		if set {
			sections = append(sections, name)
		}
	}
	slices.Sort(sections)
	s.audit.Record(ctx, actor, "settings.update", "settings", "", map[string]any{"sections": sections})
	return redact(cfg, s.settings.GoogleFromEnv()), nil
}

type ArtifactUsage struct {
	*ArtifactView
	FileBytes int64 `json:"fileBytes"`
	DataBytes int64 `json:"dataBytes"`
}

func (s *Admin) Artifacts(ctx context.Context, actor *domain.User) ([]ArtifactUsage, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	p := access.For(actor)
	list, err := s.artifacts.List(ctx, p, ListFilter{})
	if err != nil {
		return nil, err
	}
	out := make([]ArtifactUsage, 0, len(list))
	for _, a := range list {
		files, err := s.store.ArtifactStorageBytes(ctx, a.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, ArtifactUsage{ArtifactView: a, FileBytes: files, DataBytes: s.data.SizeBytes(a.ID)})
	}
	return out, nil
}

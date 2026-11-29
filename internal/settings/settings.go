// Package settings holds instance configuration edited in the admin panel. It is
// stored as one JSON document so new fields need no migration.
package settings

import (
	"context"
	"encoding/json"
	"strings"
	"sync"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store"
)

const storageKey = "instance"

type Google struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

func (g Google) Configured() bool { return g.ClientID != "" && g.ClientSecret != "" }

type Limits struct {
	MaxUploadMB       int `json:"maxUploadMb"`
	DataMBPerArtifact int `json:"dataMbPerArtifact"`
	DocsPerCollection int `json:"docsPerCollection"`
	DocKB             int `json:"docKb"`
	WritesPerSecond   int `json:"writesPerSecond"`
}

type BackupTarget struct {
	Kind            string `json:"kind"`
	Path            string `json:"path,omitempty"`
	Endpoint        string `json:"endpoint,omitempty"`
	Region          string `json:"region,omitempty"`
	Bucket          string `json:"bucket,omitempty"`
	Prefix          string `json:"prefix,omitempty"`
	AccessKeyID     string `json:"accessKeyId,omitempty"`
	SecretAccessKey string `json:"secretAccessKey,omitempty"`
	PathStyle       bool   `json:"pathStyle,omitempty"`
}

type Backup struct {
	Enabled       bool         `json:"enabled"`
	IntervalHours int          `json:"intervalHours"`
	Retain        int          `json:"retain"`
	Target        BackupTarget `json:"target"`
}

type Settings struct {
	Google         Google             `json:"google"`
	AllowedDomains []string           `json:"allowedDomains"`
	DefaultAccess  domain.AccessLevel `json:"defaultAccess"`
	SessionDays    int                `json:"sessionDays"`
	Limits         Limits             `json:"limits"`
	Backup         Backup             `json:"backup"`
}

func Defaults() Settings {
	return Settings{
		AllowedDomains: []string{},
		DefaultAccess:  domain.AccessInternalView,
		SessionDays:    30,
		Limits: Limits{
			MaxUploadMB:       100,
			DataMBPerArtifact: 50,
			DocsPerCollection: 10000,
			DocKB:             256,
			WritesPerSecond:   20,
		},
		Backup: Backup{IntervalHours: 24, Retain: 14, Target: BackupTarget{Kind: "dir", Path: "/backups"}},
	}
}

// DomainAllowed reports whether an email's domain may sign in without an invite.
func (s Settings) DomainAllowed(email string) bool {
	at := strings.LastIndex(email, "@")
	if at < 0 {
		return false
	}
	domain := strings.ToLower(email[at+1:])
	for _, d := range s.AllowedDomains {
		if strings.ToLower(strings.TrimSpace(d)) == domain {
			return true
		}
	}
	return false
}

// Overrides are values pinned by the environment; they win over stored settings.
type Overrides struct {
	Google Google
}

type Service struct {
	store     store.Settings
	overrides Overrides
	mu        sync.RWMutex
	cached    *Settings
}

func NewService(st store.Settings, o Overrides) *Service { return &Service{store: st, overrides: o} }

func (s *Service) Get(ctx context.Context) (Settings, error) {
	s.mu.RLock()
	if s.cached != nil {
		out := s.withOverrides(*s.cached)
		s.mu.RUnlock()
		return out, nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	loaded, err := s.load(ctx)
	if err != nil {
		return Settings{}, err
	}
	s.cached = &loaded
	return s.withOverrides(loaded), nil
}

func (s *Service) Update(ctx context.Context, fn func(*Settings) error) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := s.load(ctx)
	if err != nil {
		return Settings{}, err
	}
	if err := fn(&current); err != nil {
		return Settings{}, err
	}
	raw, err := json.Marshal(current)
	if err != nil {
		return Settings{}, err
	}
	if err := s.store.SetSetting(ctx, storageKey, string(raw)); err != nil {
		return Settings{}, err
	}
	s.cached = &current
	return s.withOverrides(current), nil
}

// GoogleFromEnv reports whether Google credentials are pinned by the environment.
func (s *Service) GoogleFromEnv() bool { return s.overrides.Google.Configured() }

func (s *Service) load(ctx context.Context) (Settings, error) {
	out := Defaults()
	raw, ok, err := s.store.GetSetting(ctx, storageKey)
	if err != nil || !ok {
		return out, err
	}
	return out, json.Unmarshal([]byte(raw), &out)
}

func (s *Service) withOverrides(in Settings) Settings {
	if s.overrides.Google.Configured() {
		in.Google = s.overrides.Google
	}
	return in
}

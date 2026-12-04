package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/profoundpanda/postview/internal/diskguard"
	"github.com/profoundpanda/postview/internal/domain"
	"github.com/profoundpanda/postview/internal/settings"
)

func TestSecretsComeOnlyFromTheEnvironment(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	admin := &domain.User{ID: "admin", Role: domain.RoleAdmin}
	secrets := settings.Secrets{Google: settings.Google{ClientID: "gid-env", ClientSecret: "gsecret-env"}, S3AccessKeyID: "akid-env", S3SecretAccessKey: "sak-env"}
	withSecrets := settings.NewService(f.svc.store, secrets)
	svc := NewAdmin(f.svc.store, withSecrets, f.svc, nil, nil, diskguard.New(t.TempDir()), f.svc.audit, Features{})

	s3 := settings.Backup{IntervalHours: 24, Retain: 7, Target: settings.BackupTarget{Kind: "s3", Bucket: "b", AccessKeyID: "akid-api", SecretAccessKey: "sak-api"}}
	view, err := svc.UpdateSettings(ctx, admin, SettingsPatch{Backup: &s3})
	if err != nil {
		t.Fatal(err)
	}
	if !view.GoogleConfigured || !view.S3KeysSet {
		t.Fatalf("environment secrets should be reported as set: %+v", view)
	}
	got, _ := withSecrets.Get(ctx)
	if got.Backup.Target.SecretAccessKey != "sak-env" || got.Google.ClientSecret != "gsecret-env" {
		t.Fatalf("settings must use the environment secrets: %+v", got.Backup.Target)
	}
	body, _ := json.Marshal(view)
	raw, _, _ := f.svc.store.GetSetting(ctx, "instance")
	for _, secret := range []string{"gid-env", "gsecret-env", "akid-env", "sak-env", "akid-api", "sak-api"} {
		if strings.Contains(string(body), secret) {
			t.Errorf("API response contains %q", secret)
		}
		if strings.Contains(raw, secret) {
			t.Errorf("stored settings contain %q", secret)
		}
	}

	noKeys := NewAdmin(f.svc.store, f.svc.settings, f.svc, nil, nil, diskguard.New(t.TempDir()), f.svc.audit, Features{})
	if _, err := noKeys.UpdateSettings(ctx, admin, SettingsPatch{Backup: &s3}); err == nil || !strings.Contains(err.Error(), "POSTVIEW_S3_ACCESS_KEY_ID") {
		t.Fatalf("an S3 target without environment keys must be refused, got %v", err)
	}

	member := &domain.User{ID: "m", Role: domain.RoleMember}
	if _, err := svc.Settings(ctx, member); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal("members must not read settings")
	}
	bad := domain.AccessPublicPassword
	if _, err := svc.UpdateSettings(ctx, admin, SettingsPatch{DefaultAccess: &bad}); err == nil {
		t.Fatal("password access can't be a default")
	}
}

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/profoundpanda/postview-oss/internal/diskguard"
	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/settings"
)

func TestSettingsNeverReturnSecrets(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	admin := &domain.User{ID: "admin", Role: domain.RoleAdmin}
	svc := NewAdmin(f.svc.store, f.svc.settings, f.svc, nil, nil, diskguard.New(t.TempDir()), f.svc.audit, Features{})

	view, err := svc.UpdateSettings(ctx, admin, SettingsPatch{Google: &settings.Google{ClientID: "id", ClientSecret: "s3cret"}})
	if err != nil {
		t.Fatal(err)
	}
	if view.Google.ClientSecret != "" || !view.GoogleSecretSet {
		t.Fatalf("secret must be redacted but reported as set: %+v", view.Google)
	}
	if _, err := svc.UpdateSettings(ctx, admin, SettingsPatch{Google: &settings.Google{ClientID: "id2"}}); err != nil {
		t.Fatal(err)
	}
	stored, _ := f.svc.settings.Get(ctx)
	if stored.Google.ClientSecret != "s3cret" || stored.Google.ClientID != "id2" {
		t.Fatalf("an empty secret must keep the stored one: %+v", stored.Google)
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

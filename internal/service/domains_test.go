package service

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/profoundpanda/postview/internal/domain"
	"github.com/profoundpanda/postview/internal/settings"
	"github.com/profoundpanda/postview/internal/store/sqlite"
)

func TestPinnedDomainsLimitWhoCanSignIn(t *testing.T) {
	ctx := context.Background()
	st, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })

	open := NewAccounts(st, settings.NewService(st, settings.Secrets{}), NewAuditor(st))
	token, _ := open.IssueSetupToken(ctx)
	admin, err := open.SignIn(ctx, ident("ada@deducta.ai"), token)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := open.Invite(ctx, admin, "contractor@gmail.com", domain.RoleMember); err != nil {
		t.Fatal(err)
	}
	if _, err := open.SignIn(ctx, ident("contractor@gmail.com"), ""); err != nil {
		t.Fatal(err)
	}

	set := settings.NewService(st, settings.Secrets{Domains: []string{"deducta.ai"}})
	acc := NewAccounts(st, set, NewAuditor(st))
	if _, err := acc.SignIn(ctx, ident("contractor@gmail.com"), ""); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("existing users outside the domain must be refused, got %v", err)
	}
	if _, err := acc.Invite(ctx, admin, "friend@gmail.com", domain.RoleMember); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("invites outside the domain must be refused, got %v", err)
	}
	u, err := acc.SignIn(ctx, ident("bob@deducta.ai"), "")
	if err != nil || u.Role != domain.RoleMember {
		t.Fatalf("addresses on the domain join as members without an invite: %v %v", u, err)
	}

	admins := NewAdmin(st, set, nil, nil, nil, nil, NewAuditor(st), Features{})
	other := []string{"example.com"}
	if _, err := admins.UpdateSettings(ctx, admin, SettingsPatch{AllowedDomains: &other}); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("pinned domains can't be changed in the admin panel, got %v", err)
	}
	days := 7
	if _, err := admins.UpdateSettings(ctx, admin, SettingsPatch{SessionDays: &days}); err != nil {
		t.Fatal(err)
	}
	if stored, _ := settings.NewService(st, settings.Secrets{}).Get(ctx); len(stored.AllowedDomains) != 0 || stored.SessionDays != 7 {
		t.Fatalf("the environment's domains must not be saved to the database: %+v", stored)
	}
	if cfg, _ := set.Get(ctx); !cfg.DomainsPinned || !slices.Equal(cfg.AllowedDomains, []string{"deducta.ai"}) {
		t.Fatalf("got %+v", cfg)
	}
}

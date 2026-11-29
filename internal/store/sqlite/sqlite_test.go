package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestArtifactVersionRoundTrip(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	now := time.Now()
	u := &domain.User{ID: "u1", Email: "Ada@Example.com", Role: domain.RoleAdmin, CreatedAt: now}
	if err := s.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	if got, err := s.GetUserByEmail(ctx, "ada@example.com"); err != nil || got.ID != "u1" {
		t.Fatalf("email lookup should be case-insensitive: %v %v", got, err)
	}

	a := &domain.Artifact{ID: "a1", Slug: "deck", Title: "Deck", OwnerID: "u1", Access: domain.AccessInternalView, CreatedAt: now, UpdatedAt: now}
	v := &domain.Version{ID: "v1", ArtifactID: "a1", Number: 1, Kind: "html", Manifest: domain.Manifest{"index.html": "abc"}, CreatedBy: "u1", CreatedAt: now, UpdatedAt: now}
	err := s.WithTx(ctx, func(tx store.Store) error {
		if err := tx.CreateArtifact(ctx, a); err != nil {
			return err
		}
		if err := tx.CreateVersion(ctx, v); err != nil {
			return err
		}
		a.CurrentVersionID = v.ID
		return tx.UpdateArtifact(ctx, a)
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetArtifactBySlug(ctx, "deck")
	if err != nil || got.CurrentVersion != 1 || got.CurrentVersionID != "v1" {
		t.Fatalf("got %+v %v", got, err)
	}
	gv, err := s.GetVersionByNumber(ctx, "a1", 1)
	if err != nil || gv.Manifest["index.html"] != "abc" {
		t.Fatalf("version %+v %v", gv, err)
	}
	if _, err := s.GetArtifact(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestTxRollback(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	boom := errors.New("boom")
	err := s.WithTx(ctx, func(tx store.Store) error {
		tx.SetSetting(ctx, "k", "v")
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatal(err)
	}
	if _, ok, _ := s.GetSetting(ctx, "k"); ok {
		t.Fatal("setting should have rolled back")
	}
}

func TestOAuthCodeIsSingleUse(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	now := time.Now()
	s.CreateUser(ctx, &domain.User{ID: "u1", Email: "a@b.c", Role: domain.RoleMember, CreatedAt: now})
	s.CreateOAuthClient(ctx, &store.OAuthClient{ID: "c1", Name: "x", RedirectURIs: []string{"https://x/cb"}, CreatedAt: now})
	code := &store.OAuthCode{CodeHash: "h", ClientID: "c1", UserID: "u1", RedirectURI: "https://x/cb", CodeChallenge: "c", ExpiresAt: now.Add(time.Minute)}
	if err := s.CreateOAuthCode(ctx, code); err != nil {
		t.Fatal(err)
	}
	if _, err := s.TakeOAuthCode(ctx, "h"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.TakeOAuthCode(ctx, "h"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second take should fail, got %v", err)
	}
}

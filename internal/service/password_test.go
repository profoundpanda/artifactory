package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/profoundpanda/postview/internal/access"
	"github.com/profoundpanda/postview/internal/artifact"
	"github.com/profoundpanda/postview/internal/domain"
)

func TestMembersCanRevealArtifactPasswords(t *testing.T) {
	f := newFixture(t)
	admin := access.For(&domain.User{ID: "admin", Role: domain.RoleAdmin})

	res, err := f.svc.Publish(f.ctx, f.owner, PublishInput{Title: "Deal room", Access: domain.AccessPublicPassword, Password: "opensesame", Files: []artifact.File{f.upload(t, "a.html", "<p>a</p>")}})
	if err != nil {
		t.Fatal(err)
	}
	slug := res.Artifact.Slug

	for _, p := range []access.Principal{f.owner, f.member, admin} {
		if got, err := f.svc.RevealPassword(f.ctx, p, slug); err != nil || got != "opensesame" {
			t.Fatalf("got %q %v", got, err)
		}
	}
	unlocked := access.Principal{Unlocked: map[string]bool{res.Artifact.ID: true}}
	if _, err := f.svc.RevealPassword(f.ctx, unlocked, slug); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("visitors who only know the password must not read it back, got %v", err)
	}

	title := "Deal room v2"
	if _, err := f.svc.Update(f.ctx, f.owner, slug, ArtifactPatch{Title: &title}); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.svc.RevealPassword(f.ctx, admin, slug); got != "opensesame" {
		t.Fatalf("an unrelated edit must keep the password, got %q", got)
	}

	next := "letmein99"
	if _, err := f.svc.Update(f.ctx, f.owner, slug, ArtifactPatch{Password: &next}); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.svc.RevealPassword(f.ctx, admin, slug); got != next {
		t.Fatalf("got %q after changing the password", got)
	}

	a, _ := f.svc.Find(f.ctx, slug)
	a.PasswordSealed = ""
	if err := f.svc.store.UpdateArtifact(f.ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.RevealPassword(f.ctx, admin, slug); err == nil || !strings.Contains(err.Error(), "set a new one") {
		t.Fatalf("a password stored only as a hash should explain how to fix it, got %v", err)
	}

	internal := domain.AccessInternalView
	if _, err := f.svc.Update(f.ctx, f.owner, slug, ArtifactPatch{Access: &internal}); err != nil {
		t.Fatal(err)
	}
	if a, _ := f.svc.Find(f.ctx, slug); a.PasswordHash != "" || a.PasswordSealed != "" {
		t.Fatal("leaving password access must drop the stored password")
	}
}

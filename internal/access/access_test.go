package access

import (
	"strings"
	"testing"
	"time"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

func TestMatrix(t *testing.T) {
	owner := &domain.User{ID: "owner", Role: domain.RoleMember}
	member := &domain.User{ID: "member", Role: domain.RoleMember}
	admin := &domain.User{ID: "admin", Role: domain.RoleAdmin}
	now := time.Now()
	disabled := &domain.User{ID: "gone", Role: domain.RoleMember, DisabledAt: &now}

	principals := map[string]Principal{
		"anonymous": Anonymous(),
		"unlocked":  {Unlocked: map[string]bool{"a": true}},
		"member":    For(member),
		"owner":     For(owner),
		"admin":     For(admin),
		"disabled":  For(disabled),
	}

	// expected[level][principal] = "vwm" flags for view/write/manage.
	expected := map[domain.AccessLevel]map[string]string{
		domain.AccessPrivate:        {"anonymous": "", "unlocked": "", "member": "", "owner": "vwm", "admin": "vwm", "disabled": ""},
		domain.AccessPublic:         {"anonymous": "v", "unlocked": "v", "member": "v", "owner": "vwm", "admin": "vwm", "disabled": "v"},
		domain.AccessPublicPassword: {"anonymous": "", "unlocked": "v", "member": "v", "owner": "vwm", "admin": "vwm", "disabled": ""},
		domain.AccessInternalView:   {"anonymous": "", "unlocked": "", "member": "v", "owner": "vwm", "admin": "vwm", "disabled": ""},
		domain.AccessInternalWrite:  {"anonymous": "", "unlocked": "", "member": "vw", "owner": "vwm", "admin": "vwm", "disabled": ""},
	}

	policy := DefaultPolicy()
	for level, row := range expected {
		art := &domain.Artifact{ID: "a", OwnerID: "owner", Access: level}
		for name, flags := range row {
			p := principals[name]
			for i, action := range []Action{View, Write, Manage} {
				want := strings.IndexByte(flags, "vwm"[i]) >= 0
				if got := policy.Can(p, action, art); got != want {
					t.Errorf("%s / %s / %s: got %v want %v", level, name, action, got, want)
				}
			}
		}
	}
}

func TestDeletedArtifactsOnlyManageable(t *testing.T) {
	now := time.Now()
	art := &domain.Artifact{ID: "a", OwnerID: "owner", Access: domain.AccessPublic, DeletedAt: &now}
	owner := For(&domain.User{ID: "owner", Role: domain.RoleMember})
	p := DefaultPolicy()
	if p.Can(Anonymous(), View, art) || p.Can(owner, View, art) {
		t.Fatal("deleted artifacts must not be viewable")
	}
	if !p.Can(owner, Manage, art) {
		t.Fatal("owner should be able to restore")
	}
}

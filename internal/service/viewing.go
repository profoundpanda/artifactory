package service

import (
	"context"
	"errors"

	"github.com/profoundpanda/postview-oss/internal/access"
	"github.com/profoundpanda/postview-oss/internal/auth"
	"github.com/profoundpanda/postview-oss/internal/domain"
)

// ErrPasswordRequired means the artifact is public behind a password the
// visitor hasn't entered yet.
var ErrPasswordRequired = domain.NewError(domain.ErrUnauthorized, "this artifact is password-protected")

// Open authorises viewing an artifact's version (0 means current) and returns it.
func (s *Artifacts) Open(ctx context.Context, p access.Principal, a *domain.Artifact, number int) (*domain.Version, error) {
	if !s.policy.Can(p, access.View, a) {
		switch {
		case a.DeletedAt != nil:
			return nil, domain.ErrNotFound
		case a.Access == domain.AccessPublicPassword && !p.Authenticated():
			return nil, ErrPasswordRequired
		case !p.Authenticated():
			return nil, domain.ErrUnauthorized
		}
		return nil, domain.ErrForbidden
	}
	if number == 0 {
		if a.CurrentVersionID == "" {
			return nil, domain.ErrNotFound
		}
		return s.store.GetVersion(ctx, a.CurrentVersionID)
	}
	return s.store.GetVersionByNumber(ctx, a.ID, number)
}

// CheckPassword verifies a visitor's password for a password-protected artifact.
// Attempts are limited per client and, because client addresses can be spoofed
// behind some proxies, per artifact as well.
func (s *Artifacts) CheckPassword(a *domain.Artifact, password, client string) error {
	if a.Access != domain.AccessPublicPassword || a.PasswordHash == "" {
		return domain.NewError(domain.ErrInvalid, "this artifact has no password")
	}
	if !s.passwordAttempts.Allow(a.ID+"|"+client) || !s.passwordAttemptsPerArtifact.Allow(a.ID) {
		return domain.NewError(domain.ErrRateLimited, "too many attempts; wait a few minutes and try again")
	}
	if !auth.VerifyPassword(password, a.PasswordHash) {
		return domain.NewError(domain.ErrForbidden, "that password isn't right")
	}
	return nil
}

// Principal resolves a user ID from an artifact-origin cookie into a principal.
func (s *Artifacts) Principal(ctx context.Context, userID string) (access.Principal, error) {
	if userID == "" {
		return access.Anonymous(), nil
	}
	u, err := s.store.GetUser(ctx, userID)
	if errors.Is(err, domain.ErrNotFound) {
		return access.Anonymous(), nil
	}
	if err != nil {
		return access.Principal{}, err
	}
	return access.For(u), nil
}

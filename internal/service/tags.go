package service

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/profoundpanda/postview/internal/domain"
	"github.com/profoundpanda/postview/internal/store"
)

const (
	maxTagsPerArtifact = 10
	maxDescription     = 300
)

var tagPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func normalizeTagName(name string) (string, error) {
	n := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(name), "#")))
	if len(n) > 32 || !tagPattern.MatchString(n) {
		return "", domain.NewError(domain.ErrInvalid, fmt.Sprintf("%q is not a valid tag: use lowercase letters, numbers and single hyphens, up to 32 characters", name))
	}
	return n, nil
}

func normalizeDescription(d string) (string, error) {
	d = strings.Join(strings.Fields(d), " ")
	if len([]rune(d)) > maxDescription {
		return "", domain.NewError(domain.ErrInvalid, fmt.Sprintf("the description must be at most %d characters", maxDescription))
	}
	return d, nil
}

// resolveTags checks that every tag exists. Tags are created on the Tags page, not by
// publishing, so a typo can't start a new one; an unknown tag is an error that lists the valid ones.
func resolveTags(ctx context.Context, st store.Store, names []string) ([]string, error) {
	existing, err := st.ListTags(ctx)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	valid := make([]string, 0, len(existing))
	for _, t := range existing {
		known[t.Name] = true
		valid = append(valid, t.Name)
	}
	out := []string{}
	for _, raw := range names {
		n := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "#")))
		if n == "" || slices.Contains(out, n) {
			continue
		}
		if !known[n] {
			if len(valid) == 0 {
				return nil, domain.NewError(domain.ErrInvalid, fmt.Sprintf("there is no tag %q: no tags have been set up yet; anyone can add them on the Tags page", n))
			}
			return nil, domain.NewError(domain.ErrInvalid, fmt.Sprintf("there is no tag %q; choose from: %s", n, strings.Join(valid, ", ")))
		}
		out = append(out, n)
	}
	if len(out) > maxTagsPerArtifact {
		return nil, domain.NewError(domain.ErrInvalid, fmt.Sprintf("an artifact can have at most %d tags", maxTagsPerArtifact))
	}
	slices.Sort(out)
	return out, nil
}

type Tags struct {
	store store.Store
	audit *Auditor
}

func NewTags(st store.Store, audit *Auditor) *Tags { return &Tags{store: st, audit: audit} }

func (s *Tags) List(ctx context.Context, actor *domain.User) ([]domain.Tag, error) {
	if actor == nil {
		return nil, domain.ErrUnauthorized
	}
	return s.store.ListTags(ctx)
}

func (s *Tags) Create(ctx context.Context, actor *domain.User, name string) (*domain.Tag, error) {
	if actor == nil {
		return nil, domain.ErrUnauthorized
	}
	n, err := normalizeTagName(name)
	if err != nil {
		return nil, err
	}
	t := &domain.Tag{Name: n, CreatedAt: time.Now()}
	err = s.store.WithTx(ctx, func(tx store.Store) error {
		if exists, err := tagExists(ctx, tx, n); err != nil {
			return err
		} else if exists {
			return domain.NewError(domain.ErrConflict, fmt.Sprintf("the tag %q already exists", n))
		}
		return tx.CreateTag(ctx, t)
	})
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, actor, "tag.create", "tag", n, nil)
	return t, nil
}

func (s *Tags) Rename(ctx context.Context, actor *domain.User, from, to string) error {
	if actor == nil {
		return domain.ErrUnauthorized
	}
	n, err := normalizeTagName(to)
	if err != nil {
		return err
	}
	if n == from {
		return nil
	}
	err = s.store.WithTx(ctx, func(tx store.Store) error {
		if exists, err := tagExists(ctx, tx, n); err != nil {
			return err
		} else if exists {
			return domain.NewError(domain.ErrConflict, fmt.Sprintf("the tag %q already exists", n))
		}
		return tx.RenameTag(ctx, from, n)
	})
	if err != nil {
		return err
	}
	s.audit.Record(ctx, actor, "tag.rename", "tag", n, map[string]any{"from": from})
	return nil
}

// Delete removes the tag from every artifact that has it.
func (s *Tags) Delete(ctx context.Context, actor *domain.User, name string) error {
	if !actor.IsAdmin() {
		return domain.ErrForbidden
	}
	if err := s.store.DeleteTag(ctx, name); err != nil {
		return err
	}
	s.audit.Record(ctx, actor, "tag.delete", "tag", name, nil)
	return nil
}

func tagExists(ctx context.Context, st store.Store, name string) (bool, error) {
	tags, err := st.ListTags(ctx)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(tags, func(t domain.Tag) bool { return t.Name == name }), nil
}

package service

import (
	"context"
	"strings"
	"time"

	"github.com/profoundpanda/postview-oss/internal/auth"
	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store"
)

type Keys struct {
	store store.Store
	audit *Auditor
}

func NewKeys(st store.Store, a *Auditor) *Keys { return &Keys{store: st, audit: a} }

type CreatedKey struct {
	domain.APIKey
	Key string `json:"key"`
}

// Create issues an API key acting as actor. The raw key is returned only once.
func (s *Keys) Create(ctx context.Context, actor *domain.User, label string, ttl time.Duration) (*CreatedKey, error) {
	if actor == nil {
		return nil, domain.ErrUnauthorized
	}
	label = strings.TrimSpace(label)
	if label == "" {
		label = "API key"
	}
	if len(label) > 80 {
		label = label[:80]
	}
	raw := auth.RandomToken(auth.APIKeyPrefix)
	rec := &store.APIKeyRecord{
		APIKey: domain.APIKey{ID: newID(), UserID: actor.ID, Label: label, Prefix: raw[:len(auth.APIKeyPrefix)+6], CreatedAt: time.Now()},
		Hash:   auth.HashToken(raw),
	}
	if ttl > 0 {
		exp := time.Now().Add(ttl)
		rec.ExpiresAt = &exp
	}
	if err := s.store.CreateAPIKey(ctx, rec); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, actor, "api_key.create", "api_key", rec.ID, map[string]string{"label": label})
	return &CreatedKey{APIKey: rec.APIKey, Key: raw}, nil
}

// List returns the actor's keys, or every key when an admin asks for all.
func (s *Keys) List(ctx context.Context, actor *domain.User, all bool) ([]domain.APIKey, error) {
	if actor == nil {
		return nil, domain.ErrUnauthorized
	}
	userID := actor.ID
	if all {
		if !actor.IsAdmin() {
			return nil, domain.ErrForbidden
		}
		userID = ""
	}
	keys, err := s.store.ListAPIKeys(ctx, userID)
	if keys == nil {
		keys = []domain.APIKey{}
	}
	return keys, err
}

func (s *Keys) Revoke(ctx context.Context, actor *domain.User, id string) error {
	if actor == nil {
		return domain.ErrUnauthorized
	}
	keys, err := s.store.ListAPIKeys(ctx, "")
	if err != nil {
		return err
	}
	for _, k := range keys {
		if k.ID == id {
			if k.UserID != actor.ID && !actor.IsAdmin() {
				return domain.ErrForbidden
			}
			if err := s.store.DeleteAPIKey(ctx, id); err != nil {
				return err
			}
			s.audit.Record(ctx, actor, "api_key.revoke", "api_key", id, nil)
			return nil
		}
	}
	return domain.ErrNotFound
}

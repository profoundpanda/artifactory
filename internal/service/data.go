package service

import (
	"context"

	"github.com/profoundpanda/postview-oss/internal/access"
	"github.com/profoundpanda/postview-oss/internal/appdata"
	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store"
)

// Data applies the access policy to an artifact's live data.
type Data struct {
	Engine    *appdata.Engine
	artifacts *Artifacts
	users     store.Users
}

func NewData(engine *appdata.Engine, artifacts *Artifacts, users store.Users) *Data {
	return &Data{Engine: engine, artifacts: artifacts, users: users}
}

// Caller resolves what principal may do with the artifact's data.
func (s *Data) Caller(p access.Principal, a *domain.Artifact) appdata.Caller {
	return appdata.Caller{
		UserID:    p.UserID(),
		CanWrite:  s.artifacts.policy.Can(p, access.Write, a),
		CanManage: s.artifacts.policy.Can(p, access.Manage, a),
	}
}

// People lists members the artifact can show, for assignee pickers and avatars.
// Anonymous visitors get nobody, so public artifacts never expose the directory.
func (s *Data) People(ctx context.Context, p access.Principal) ([]Person, error) {
	out := []Person{}
	if !p.Authenticated() {
		return out, nil
	}
	users, err := s.users.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	for i := range users {
		if users[i].Active() {
			out = append(out, *personOf(&users[i]))
		}
	}
	return out, nil
}

// Dump returns raw app data to the artifact's owner or an admin.
func (s *Data) Dump(ctx context.Context, p access.Principal, ref, collection string, limit int) (any, error) {
	a, err := s.artifacts.Find(ctx, ref)
	if err != nil {
		return nil, err
	}
	if !s.artifacts.policy.Can(p, access.Manage, a) {
		return nil, domain.NewError(domain.ErrForbidden, "only the owner or an administrator can read raw app data")
	}
	return s.Engine.Dump(ctx, a.ID, collection, limit)
}

func (s *Data) Delete(ctx context.Context, artifactID string) error {
	return s.Engine.Delete(ctx, artifactID)
}

// Reset deletes all of an artifact's live data.
func (s *Data) Reset(ctx context.Context, p access.Principal, ref string) error {
	a, err := s.artifacts.Find(ctx, ref)
	if err != nil {
		return err
	}
	if !s.artifacts.policy.Can(p, access.Manage, a) {
		return domain.NewError(domain.ErrForbidden, "only the owner or an administrator can reset app data")
	}
	if err := s.Engine.Delete(ctx, a.ID); err != nil {
		return err
	}
	s.artifacts.audit.Record(ctx, p.User, "artifact.data_reset", "artifact", a.ID, nil)
	return nil
}

func (s *Data) SizeBytes(artifactID string) int64 { return s.Engine.SizeBytes(artifactID) }

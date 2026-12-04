package app

import (
	"context"

	"github.com/profoundpanda/postview/internal/domain"
	"github.com/profoundpanda/postview/internal/settings"
	"github.com/profoundpanda/postview/internal/store/sqlite"
)

// permittedUsers hides users outside POSTVIEW_ALLOWED_DOMAINS from session and
// token lookups, so setting it also ends sessions and keys that already exist.
type permittedUsers struct {
	*sqlite.Store
	settings *settings.Service
}

func (p permittedUsers) GetUser(ctx context.Context, id string) (*domain.User, error) {
	u, err := p.Store.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}
	cfg, err := p.settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.EmailPermitted(u.Email) {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

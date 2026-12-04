package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store"
)

const (
	APIKeyPrefix       = "pvk_"
	AccessTokenPrefix  = "pva_"
	RefreshTokenPrefix = "pvr_"
)

type BearerStore interface {
	GetAPIKeyByHash(ctx context.Context, hash string) (*store.APIKeyRecord, error)
	TouchAPIKey(ctx context.Context, id string, at time.Time) error
	GetOAuthToken(ctx context.Context, tokenHash string) (*store.OAuthToken, error)
	GetUser(ctx context.Context, id string) (*domain.User, error)
}

// Bearer authenticates API keys (CLI, CI) and OAuth access tokens (MCP clients)
// sent as "Authorization: Bearer <token>".
type Bearer struct{ store BearerStore }

func NewBearer(st BearerStore) *Bearer { return &Bearer{store: st} }

type Credential struct {
	User      *domain.User
	ExpiresAt time.Time
	ClientID  string
}

func (b *Bearer) Authenticate(r *http.Request) (*domain.User, error) {
	token, ok := BearerToken(r)
	if !ok {
		return nil, nil
	}
	cred, err := b.Verify(r.Context(), token)
	if err != nil {
		return nil, domain.NewError(domain.ErrUnauthorized, "invalid or expired token")
	}
	return cred.User, nil
}

// APIKeysOnly authenticates API keys and refuses OAuth access tokens. Those are
// issued to assistants for /mcp; accepted elsewhere, an assistant could mint
// itself a permanent API key or use the admin endpoints.
func (b *Bearer) APIKeysOnly() Authenticator {
	return AuthenticatorFunc(func(r *http.Request) (*domain.User, error) {
		token, ok := BearerToken(r)
		if ok && !strings.HasPrefix(token, APIKeyPrefix) {
			return nil, domain.NewError(domain.ErrUnauthorized, "this token only works on the MCP endpoint; use an API key or sign in")
		}
		return b.Authenticate(r)
	})
}

func BearerToken(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(h, "Bearer ")
	return strings.TrimSpace(token), ok && token != ""
}

var errInvalid = errors.New("invalid token")

func (b *Bearer) Verify(ctx context.Context, token string) (*Credential, error) {
	now := time.Now()
	var userID, clientID string
	expires := now.Add(24 * time.Hour)
	switch {
	case strings.HasPrefix(token, APIKeyPrefix):
		k, err := b.store.GetAPIKeyByHash(ctx, HashToken(token))
		if err != nil {
			return nil, errInvalid
		}
		if k.ExpiresAt != nil {
			if now.After(*k.ExpiresAt) {
				return nil, errInvalid
			}
			expires = *k.ExpiresAt
		}
		if k.LastUsedAt == nil || now.Sub(*k.LastUsedAt) > time.Minute {
			b.store.TouchAPIKey(ctx, k.ID, now)
		}
		userID = k.UserID
	case strings.HasPrefix(token, AccessTokenPrefix):
		t, err := b.store.GetOAuthToken(ctx, HashToken(token))
		if err != nil || t.Kind != store.TokenAccess || now.After(t.ExpiresAt) {
			return nil, errInvalid
		}
		userID, clientID, expires = t.UserID, t.ClientID, t.ExpiresAt
	default:
		return nil, errInvalid
	}
	u, err := b.store.GetUser(ctx, userID)
	if err != nil || !u.Active() {
		return nil, errInvalid
	}
	return &Credential{User: u, ExpiresAt: expires, ClientID: clientID}, nil
}

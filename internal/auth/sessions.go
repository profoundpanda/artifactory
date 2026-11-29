package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store"
)

const sessionCookie = "pv_session"

type SessionStore interface {
	store.Sessions
	GetUser(ctx context.Context, id string) (*domain.User, error)
}

// Sessions manages dashboard sign-in sessions on the app origin.
type Sessions struct {
	store   SessionStore
	cookies Cookies
	ttl     func(ctx context.Context) time.Duration
}

func NewSessions(st SessionStore, cookies Cookies, ttl func(ctx context.Context) time.Duration) *Sessions {
	return &Sessions{store: st, cookies: cookies, ttl: ttl}
}

func (s *Sessions) Create(ctx context.Context, w http.ResponseWriter, userID string) error {
	token := RandomToken("")
	ttl := s.ttl(ctx)
	now := time.Now()
	if err := s.store.CreateSession(ctx, store.Session{TokenHash: HashToken(token), UserID: userID, CreatedAt: now, ExpiresAt: now.Add(ttl)}); err != nil {
		return err
	}
	s.cookies.Set(w, sessionCookie, token, ttl, http.SameSiteLaxMode)
	return nil
}

// User returns the signed-in, active user for the request, or nil.
func (s *Sessions) User(r *http.Request) (*domain.User, error) {
	token := s.cookies.Get(r, sessionCookie)
	if token == "" {
		return nil, nil
	}
	sess, err := s.store.GetSession(r.Context(), HashToken(token))
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if time.Now().After(sess.ExpiresAt) {
		return nil, nil
	}
	u, err := s.store.GetUser(r.Context(), sess.UserID)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && !u.Active()) {
		return nil, nil
	}
	return u, err
}

func (s *Sessions) Destroy(w http.ResponseWriter, r *http.Request) error {
	token := s.cookies.Get(r, sessionCookie)
	s.cookies.Clear(w, sessionCookie)
	if token == "" {
		return nil
	}
	return s.store.DeleteSession(r.Context(), HashToken(token))
}

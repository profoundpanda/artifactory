package auth

import (
	"context"
	"net/http"
)

// Identity is what a sign-in provider vouches for.
type Identity struct {
	Provider      string
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
	AvatarURL     string
}

type AuthRequest struct {
	State         string
	RedirectURI   string
	CodeChallenge string
}

type ExchangeRequest struct {
	RedirectURI  string
	CodeVerifier string
}

// Provider is a way for people to sign in. Adding one (OIDC, SAML, email links)
// means implementing this interface and registering it.
type Provider interface {
	ID() string
	Name() string
	Enabled(ctx context.Context) bool
	AuthURL(ctx context.Context, req AuthRequest) (string, error)
	// Exchange completes sign-in from the provider's callback request.
	Exchange(ctx context.Context, r *http.Request, req ExchangeRequest) (*Identity, error)
}

type Registry struct{ providers []Provider }

func NewRegistry(providers ...Provider) *Registry { return &Registry{providers: providers} }

func (r *Registry) Get(id string) (Provider, bool) {
	for _, p := range r.providers {
		if p.ID() == id {
			return p, true
		}
	}
	return nil, false
}

func (r *Registry) Enabled(ctx context.Context) []Provider {
	var out []Provider
	for _, p := range r.providers {
		if p.Enabled(ctx) {
			out = append(out, p)
		}
	}
	return out
}

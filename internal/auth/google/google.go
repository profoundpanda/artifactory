// Package google signs people in with Google accounts via OpenID Connect.
package google

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/profoundpanda/postview/internal/auth"
	"github.com/profoundpanda/postview/internal/domain"
	"github.com/profoundpanda/postview/internal/settings"
)

const issuer = "https://accounts.google.com"

type Provider struct {
	settings *settings.Service

	mu   sync.Mutex
	oidc *oidc.Provider
}

func New(s *settings.Service) *Provider { return &Provider{settings: s} }

func (p *Provider) ID() string   { return "google" }
func (p *Provider) Name() string { return "Google" }

func (p *Provider) Enabled(ctx context.Context) bool {
	s, err := p.settings.Get(ctx)
	return err == nil && s.Google.Configured()
}

func (p *Provider) AuthURL(ctx context.Context, req auth.AuthRequest) (string, error) {
	cfg, _, err := p.config(ctx, req.RedirectURI)
	if err != nil {
		return "", err
	}
	opts := []oauth2.AuthCodeOption{
		oauth2.SetAuthURLParam("code_challenge", req.CodeChallenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("prompt", "select_account"),
	}
	// hd only narrows Google's account chooser; Exchange still checks the domain.
	if s, err := p.settings.Get(ctx); err == nil && s.DomainsPinned && len(s.AllowedDomains) == 1 {
		opts = append(opts, oauth2.SetAuthURLParam("hd", s.AllowedDomains[0]))
	}
	return cfg.AuthCodeURL(req.State, opts...), nil
}

func (p *Provider) Exchange(ctx context.Context, r *http.Request, req auth.ExchangeRequest) (*auth.Identity, error) {
	if e := r.URL.Query().Get("error"); e != "" {
		return nil, errors.New("Google sign-in was cancelled or refused: " + e)
	}
	cfg, provider, err := p.config(ctx, req.RedirectURI)
	if err != nil {
		return nil, err
	}
	tok, err := cfg.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(req.CodeVerifier))
	if err != nil {
		return nil, err
	}
	rawID, ok := tok.Extra("id_token").(string)
	if !ok {
		return nil, errors.New("Google did not return an ID token")
	}
	idToken, err := provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}).Verify(ctx, rawID)
	if err != nil {
		return nil, err
	}
	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
		HostedDomain  string `json:"hd"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return nil, err
	}
	s, err := p.settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	if err := checkHostedDomain(s, claims.Email, claims.HostedDomain); err != nil {
		return nil, err
	}
	return &auth.Identity{
		Provider:      p.ID(),
		Subject:       idToken.Subject,
		Email:         claims.Email,
		EmailVerified: claims.EmailVerified,
		Name:          claims.Name,
		AvatarURL:     claims.Picture,
	}, nil
}

func (p *Provider) config(ctx context.Context, redirectURI string) (*oauth2.Config, *oidc.Provider, error) {
	s, err := p.settings.Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	if !s.Google.Configured() {
		return nil, nil, errors.New("Google sign-in is not configured")
	}
	provider, err := p.discover(ctx)
	if err != nil {
		return nil, nil, err
	}
	return &oauth2.Config{
		ClientID:     s.Google.ClientID,
		ClientSecret: s.Google.ClientSecret,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  redirectURI,
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
	}, provider, nil
}

func (p *Provider) discover(ctx context.Context) (*oidc.Provider, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.oidc != nil {
		return p.oidc, nil
	}
	provider, err := oidc.NewProvider(context.WithoutCancel(ctx), issuer)
	if err != nil {
		return nil, err
	}
	p.oidc = provider
	return provider, nil
}

// checkHostedDomain admits an address on an allowed domain only from that
// domain's Google Workspace. A personal Google account can be registered with
// a work address, and email_verified alone doesn't show the company manages it.
func checkHostedDomain(s settings.Settings, email, hd string) error {
	if !s.DomainAllowed(email) {
		return nil
	}
	domainPart := email[strings.LastIndex(email, "@")+1:]
	if !strings.EqualFold(hd, domainPart) {
		return domain.NewError(domain.ErrForbidden, "sign in with your "+strings.ToLower(domainPart)+" Google Workspace account, not a personal Google account")
	}
	return nil
}

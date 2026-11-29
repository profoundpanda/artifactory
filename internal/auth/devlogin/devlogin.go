// Package devlogin is a sign-in provider for local development and tests: it
// accepts any email address without verification. The server refuses to enable
// it unless the instance only listens on localhost.
package devlogin

import (
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"github.com/profoundpanda/postview-oss/internal/auth"
)

type Provider struct{ loginURL string }

// New takes the URL of the page that renders the development login form.
func New(loginURL string) *Provider { return &Provider{loginURL: loginURL} }

func (p *Provider) ID() string                   { return "dev" }
func (p *Provider) Name() string                 { return "Development sign-in" }
func (p *Provider) Enabled(context.Context) bool { return true }

func (p *Provider) AuthURL(_ context.Context, req auth.AuthRequest) (string, error) {
	q := url.Values{"state": {req.State}, "redirect_uri": {req.RedirectURI}}
	return p.loginURL + "?" + q.Encode(), nil
}

func (p *Provider) Exchange(_ context.Context, r *http.Request, _ auth.ExchangeRequest) (*auth.Identity, error) {
	email := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("email")))
	if !strings.Contains(email, "@") {
		return nil, errors.New("enter an email address")
	}
	name, _, _ := strings.Cut(email, "@")
	return &auth.Identity{Provider: p.ID(), Subject: email, Email: email, EmailVerified: true, Name: name}, nil
}

var page = template.Must(template.New("dev").Parse(`<!doctype html><meta charset="utf-8"><title>Development sign-in</title>
<style>body{font:15px system-ui;max-width:360px;margin:15vh auto;padding:0 16px}input,button{font:inherit;padding:8px 10px;width:100%;box-sizing:border-box;margin-top:8px}</style>
<h1>Development sign-in</h1><p>Any email works. This provider is only available on localhost.</p>
<form method="get" action="{{.Callback}}"><input type="hidden" name="state" value="{{.State}}">
<input name="email" type="email" placeholder="you@example.com" required autofocus><button>Sign in</button></form>`))

// LoginForm renders the development login page, submitting to callback.
func LoginForm(callback string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		page.Execute(w, map[string]string{"Callback": callback, "State": r.URL.Query().Get("state")})
	}
}

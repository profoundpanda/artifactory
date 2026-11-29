// Package oauth is the OAuth 2.1 authorization server MCP clients use to act on
// behalf of a signed-in person: metadata discovery (RFC 8414, RFC 9728),
// dynamic client registration (RFC 7591), authorization code with PKCE, and
// rotating refresh tokens.
package oauth

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/profoundpanda/postview-oss/internal/auth"
	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store"
)

const (
	Scope           = "artifacts"
	codeTTL         = 10 * time.Minute
	accessTokenTTL  = time.Hour
	refreshTokenTTL = 60 * 24 * time.Hour
)

type Auditor interface {
	Record(ctx context.Context, actor *domain.User, action, targetType, targetID string, detail any)
}

type Server struct {
	store    store.Store
	issuer   string
	resource string
	audit    Auditor
}

// New creates the server. issuer is the base URL; resource is the protected MCP URL.
func New(st store.Store, issuer, resource string, audit Auditor) *Server {
	return &Server{store: st, issuer: strings.TrimSuffix(issuer, "/"), resource: resource, audit: audit}
}

// Error is an OAuth protocol error (RFC 6749 §5.2).
type Error struct {
	Code        string `json:"error"`
	Description string `json:"error_description,omitempty"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Description }

func oauthErr(code, desc string) error { return &Error{Code: code, Description: desc} }

type RegistrationRequest struct {
	ClientName              string   `json:"client_name"`
	RedirectURIs            []string `json:"redirect_uris"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
}

type RegistrationResponse struct {
	ClientID                string   `json:"client_id"`
	ClientSecret            string   `json:"client_secret,omitempty"`
	ClientIDIssuedAt        int64    `json:"client_id_issued_at"`
	ClientName              string   `json:"client_name"`
	RedirectURIs            []string `json:"redirect_uris"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
}

func (s *Server) Register(ctx context.Context, req RegistrationRequest) (*RegistrationResponse, error) {
	if len(req.RedirectURIs) == 0 || len(req.RedirectURIs) > 10 {
		return nil, oauthErr("invalid_redirect_uri", "provide between 1 and 10 redirect_uris")
	}
	for _, u := range req.RedirectURIs {
		if err := validRedirect(u); err != nil {
			return nil, err
		}
	}
	method := req.TokenEndpointAuthMethod
	if method == "" {
		method = "none"
	}
	if method != "none" && method != "client_secret_post" && method != "client_secret_basic" {
		return nil, oauthErr("invalid_client_metadata", "unsupported token_endpoint_auth_method")
	}
	name := strings.TrimSpace(req.ClientName)
	if name == "" {
		name = "MCP client"
	}
	if len(name) > 100 {
		name = name[:100]
	}
	c := &store.OAuthClient{ID: "pvc_" + strings.ToLower(auth.RandomToken("")[:24]), Name: name, RedirectURIs: req.RedirectURIs, CreatedAt: time.Now()}
	resp := &RegistrationResponse{
		ClientID: c.ID, ClientIDIssuedAt: c.CreatedAt.Unix(), ClientName: name, RedirectURIs: req.RedirectURIs,
		TokenEndpointAuthMethod: method, GrantTypes: []string{"authorization_code", "refresh_token"}, ResponseTypes: []string{"code"},
	}
	if method != "none" {
		secret := auth.RandomToken("pvs_")
		c.SecretHash = auth.HashToken(secret)
		resp.ClientSecret = secret
	}
	if err := s.store.CreateOAuthClient(ctx, c); err != nil {
		return nil, err
	}
	return resp, nil
}

// validRedirect accepts https URLs, loopback http URLs and private-use schemes
// used by native apps, never fragments.
func validRedirect(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Fragment != "" || u.Scheme == "" {
		return oauthErr("invalid_redirect_uri", "invalid redirect URI "+raw)
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		if h := u.Hostname(); h == "localhost" || h == "127.0.0.1" || h == "::1" {
			return nil
		}
	case "javascript", "data", "file", "vbscript":
	default:
		if strings.Contains(u.Scheme, ".") {
			return nil
		}
	}
	return oauthErr("invalid_redirect_uri", "redirect URIs must use https, a loopback address, or an app scheme")
}

type AuthorizeRequest struct {
	ClientID            string
	RedirectURI         string
	ResponseType        string
	State               string
	CodeChallenge       string
	CodeChallengeMethod string
	Scope               string
	Resource            string
}

func AuthorizeRequestFrom(q url.Values) AuthorizeRequest {
	return AuthorizeRequest{
		ClientID: q.Get("client_id"), RedirectURI: q.Get("redirect_uri"), ResponseType: q.Get("response_type"),
		State: q.Get("state"), CodeChallenge: q.Get("code_challenge"), CodeChallengeMethod: q.Get("code_challenge_method"),
		Scope: q.Get("scope"), Resource: q.Get("resource"),
	}
}

// ErrBadClient means the client or redirect URI can't be trusted, so errors must
// be shown to the person instead of redirecting.
var ErrBadClient = errors.New("unknown client or redirect URI")

// Validate checks an authorization request. It returns ErrBadClient when the
// client can't be redirected to, or an *Error to send back to the client.
func (s *Server) Validate(ctx context.Context, req AuthorizeRequest) (*store.OAuthClient, error) {
	c, err := s.store.GetOAuthClient(ctx, req.ClientID)
	if err != nil {
		return nil, ErrBadClient
	}
	if !slices.Contains(c.RedirectURIs, req.RedirectURI) {
		return nil, ErrBadClient
	}
	if req.ResponseType != "code" {
		return c, oauthErr("unsupported_response_type", "only response_type=code is supported")
	}
	if req.CodeChallenge == "" || req.CodeChallengeMethod != "S256" {
		return c, oauthErr("invalid_request", "PKCE with code_challenge_method=S256 is required")
	}
	if req.Resource != "" && !s.validResource(req.Resource) {
		return c, oauthErr("invalid_target", "unknown resource")
	}
	return c, nil
}

func (s *Server) validResource(r string) bool {
	r = strings.TrimSuffix(r, "/")
	return r == s.resource || r == s.issuer
}

// Approve issues an authorization code for user and returns the redirect URL.
func (s *Server) Approve(ctx context.Context, user *domain.User, req AuthorizeRequest) (string, error) {
	c, err := s.Validate(ctx, req)
	if err != nil {
		return "", err
	}
	code := auth.RandomToken("")
	if err := s.store.CreateOAuthCode(ctx, &store.OAuthCode{
		CodeHash: auth.HashToken(code), ClientID: c.ID, UserID: user.ID, RedirectURI: req.RedirectURI,
		CodeChallenge: req.CodeChallenge, Resource: req.Resource, Scope: Scope, ExpiresAt: time.Now().Add(codeTTL),
	}); err != nil {
		return "", err
	}
	s.audit.Record(ctx, user, "oauth.authorize", "oauth_client", c.ID, map[string]string{"client": c.Name})
	return redirectWith(req.RedirectURI, url.Values{"code": {code}, "state": {req.State}, "iss": {s.issuer}}), nil
}

// DenyURL is where to send the person after they decline.
func DenyURL(req AuthorizeRequest) string {
	return ErrorRedirect(req, &Error{Code: "access_denied", Description: "the user declined"})
}

func ErrorRedirect(req AuthorizeRequest, e *Error) string {
	return redirectWith(req.RedirectURI, url.Values{"error": {e.Code}, "error_description": {e.Description}, "state": {req.State}})
}

func redirectWith(base string, params url.Values) string {
	u, _ := url.Parse(base)
	q := u.Query()
	for k, v := range params {
		if len(v) > 0 && v[0] != "" {
			q.Set(k, v[0])
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

type TokenRequest struct {
	GrantType    string
	Code         string
	RedirectURI  string
	ClientID     string
	ClientSecret string
	CodeVerifier string
	RefreshToken string
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

func (s *Server) Token(ctx context.Context, req TokenRequest) (*TokenResponse, error) {
	c, err := s.authenticateClient(ctx, req)
	if err != nil {
		return nil, err
	}
	switch req.GrantType {
	case "authorization_code":
		code, err := s.store.TakeOAuthCode(ctx, auth.HashToken(req.Code))
		if err != nil || time.Now().After(code.ExpiresAt) || code.ClientID != c.ID || code.RedirectURI != req.RedirectURI {
			return nil, oauthErr("invalid_grant", "the authorization code is invalid or expired")
		}
		if !auth.VerifyPKCE(req.CodeVerifier, code.CodeChallenge) {
			return nil, oauthErr("invalid_grant", "PKCE verification failed")
		}
		return s.issue(ctx, c.ID, code.UserID, code.Resource)
	case "refresh_token":
		hash := auth.HashToken(req.RefreshToken)
		t, err := s.store.GetOAuthToken(ctx, hash)
		if err != nil || t.Kind != store.TokenRefresh || t.ClientID != c.ID || time.Now().After(t.ExpiresAt) {
			return nil, oauthErr("invalid_grant", "the refresh token is invalid or expired")
		}
		if err := s.store.DeleteOAuthToken(ctx, hash); err != nil {
			return nil, err
		}
		u, err := s.store.GetUser(ctx, t.UserID)
		if err != nil || !u.Active() {
			return nil, oauthErr("invalid_grant", "the account is no longer active")
		}
		return s.issue(ctx, c.ID, t.UserID, t.Resource)
	}
	return nil, oauthErr("unsupported_grant_type", "use authorization_code or refresh_token")
}

func (s *Server) authenticateClient(ctx context.Context, req TokenRequest) (*store.OAuthClient, error) {
	c, err := s.store.GetOAuthClient(ctx, req.ClientID)
	if err != nil {
		return nil, oauthErr("invalid_client", "unknown client")
	}
	if c.SecretHash != "" && auth.HashToken(req.ClientSecret) != c.SecretHash {
		return nil, oauthErr("invalid_client", "client authentication failed")
	}
	return c, nil
}

func (s *Server) issue(ctx context.Context, clientID, userID, resource string) (*TokenResponse, error) {
	now := time.Now()
	access := auth.RandomToken(auth.AccessTokenPrefix)
	refresh := auth.RandomToken(auth.RefreshTokenPrefix)
	for _, t := range []*store.OAuthToken{
		{TokenHash: auth.HashToken(access), Kind: store.TokenAccess, ClientID: clientID, UserID: userID, Scope: Scope, Resource: resource, CreatedAt: now, ExpiresAt: now.Add(accessTokenTTL)},
		{TokenHash: auth.HashToken(refresh), Kind: store.TokenRefresh, ClientID: clientID, UserID: userID, Scope: Scope, Resource: resource, CreatedAt: now, ExpiresAt: now.Add(refreshTokenTTL)},
	} {
		if err := s.store.CreateOAuthToken(ctx, t); err != nil {
			return nil, err
		}
	}
	return &TokenResponse{AccessToken: access, TokenType: "Bearer", ExpiresIn: int(accessTokenTTL.Seconds()), RefreshToken: refresh, Scope: Scope}, nil
}

func (s *Server) Clients(ctx context.Context, actor *domain.User) ([]store.OAuthClient, error) {
	if !actor.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	return s.store.ListOAuthClients(ctx)
}

func (s *Server) RevokeClient(ctx context.Context, actor *domain.User, id string) error {
	if !actor.IsAdmin() {
		return domain.ErrForbidden
	}
	if err := s.store.DeleteOAuthClient(ctx, id); err != nil {
		return err
	}
	s.audit.Record(ctx, actor, "oauth.client_revoke", "oauth_client", id, nil)
	return nil
}

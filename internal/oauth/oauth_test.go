package oauth

import (
	"context"
	"errors"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/profoundpanda/postview-oss/internal/auth"
	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store/sqlite"
)

type noAudit struct{}

func (noAudit) Record(context.Context, *domain.User, string, string, string, any) {}

func TestAuthorizationCodeFlow(t *testing.T) {
	ctx := context.Background()
	st, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	user := &domain.User{ID: "u1", Email: "a@b.c", Role: domain.RoleMember, CreatedAt: time.Now()}
	st.CreateUser(ctx, user)
	s := New(st, "https://pv.test", "https://pv.test/mcp", noAudit{})

	if _, err := s.Register(ctx, RegistrationRequest{RedirectURIs: []string{"http://evil.com/cb"}}); err == nil {
		t.Fatal("plain http redirect to a remote host must be rejected")
	}
	reg, err := s.Register(ctx, RegistrationRequest{ClientName: "Claude", RedirectURIs: []string{"https://claude.ai/api/mcp/auth_callback"}})
	if err != nil {
		t.Fatal(err)
	}

	verifier := auth.RandomToken("")
	req := AuthorizeRequest{ClientID: reg.ClientID, RedirectURI: reg.RedirectURIs[0], ResponseType: "code", State: "xyz",
		CodeChallenge: auth.PKCEChallenge(verifier), CodeChallengeMethod: "S256", Resource: "https://pv.test/mcp"}
	if _, err := s.Validate(ctx, AuthorizeRequest{ClientID: reg.ClientID, RedirectURI: "https://other/cb"}); !errors.Is(err, ErrBadClient) {
		t.Fatalf("mismatched redirect must not be trusted, got %v", err)
	}
	redirect, err := s.Approve(ctx, user, req)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(redirect)
	code := u.Query().Get("code")
	if code == "" || u.Query().Get("state") != "xyz" {
		t.Fatalf("bad redirect %s", redirect)
	}

	if _, err := s.Token(ctx, TokenRequest{GrantType: "authorization_code", ClientID: reg.ClientID, Code: code, RedirectURI: req.RedirectURI, CodeVerifier: auth.RandomToken("")}); err == nil {
		t.Fatal("wrong verifier must fail")
	}
	redirect, _ = s.Approve(ctx, user, req)
	u, _ = url.Parse(redirect)
	tok, err := s.Token(ctx, TokenRequest{GrantType: "authorization_code", ClientID: reg.ClientID, Code: u.Query().Get("code"), RedirectURI: req.RedirectURI, CodeVerifier: verifier})
	if err != nil {
		t.Fatal(err)
	}
	cred, err := auth.NewBearer(st).Verify(ctx, tok.AccessToken)
	if err != nil || cred.User.ID != "u1" {
		t.Fatalf("access token should authenticate: %v", err)
	}

	refreshed, err := s.Token(ctx, TokenRequest{GrantType: "refresh_token", ClientID: reg.ClientID, RefreshToken: tok.RefreshToken})
	if err != nil || refreshed.AccessToken == tok.AccessToken {
		t.Fatalf("refresh: %v", err)
	}
	if _, err := s.Token(ctx, TokenRequest{GrantType: "refresh_token", ClientID: reg.ClientID, RefreshToken: tok.RefreshToken}); err == nil {
		t.Fatal("refresh tokens must rotate")
	}
}

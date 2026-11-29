package oauth

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

type Metadata struct {
	Issuer                            string   `json:"issuer"`
	AuthorizationEndpoint             string   `json:"authorization_endpoint"`
	TokenEndpoint                     string   `json:"token_endpoint"`
	RegistrationEndpoint              string   `json:"registration_endpoint"`
	ResponseTypesSupported            []string `json:"response_types_supported"`
	GrantTypesSupported               []string `json:"grant_types_supported"`
	CodeChallengeMethodsSupported     []string `json:"code_challenge_methods_supported"`
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported"`
	ScopesSupported                   []string `json:"scopes_supported"`
}

func (s *Server) Metadata() Metadata {
	return Metadata{
		Issuer:                            s.issuer,
		AuthorizationEndpoint:             s.issuer + "/oauth/authorize",
		TokenEndpoint:                     s.issuer + "/oauth/token",
		RegistrationEndpoint:              s.issuer + "/oauth/register",
		ResponseTypesSupported:            []string{"code"},
		GrantTypesSupported:               []string{"authorization_code", "refresh_token"},
		CodeChallengeMethodsSupported:     []string{"S256"},
		TokenEndpointAuthMethodsSupported: []string{"none", "client_secret_post", "client_secret_basic"},
		ScopesSupported:                   []string{Scope},
	}
}

// ResourceMetadataURL is where clients discover which server protects the MCP endpoint.
func (s *Server) ResourceMetadataURL() string {
	u, _ := url.Parse(s.resource)
	return s.issuer + "/.well-known/oauth-protected-resource" + u.Path
}

// UserLookup returns the person signed in to the dashboard, if any.
type UserLookup func(r *http.Request) (*domain.User, error)

// Routes registers the public protocol endpoints. consentPath is the dashboard
// page that asks the person to approve a client.
func (s *Server) Routes(mux *http.ServeMux, user UserLookup, consentPath string) {
	resourceMeta := func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"resource":                 s.resource,
			"authorization_servers":    []string{s.issuer},
			"scopes_supported":         []string{Scope},
			"bearer_methods_supported": []string{"header"},
		})
	}
	mux.HandleFunc("GET /.well-known/oauth-protected-resource", cors(resourceMeta))
	mux.HandleFunc("GET /.well-known/oauth-protected-resource/{path...}", cors(resourceMeta))
	mux.HandleFunc("GET /.well-known/oauth-authorization-server", cors(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.Metadata())
	}))
	mux.HandleFunc("OPTIONS /.well-known/", cors(func(http.ResponseWriter, *http.Request) {}))
	mux.HandleFunc("OPTIONS /oauth/{endpoint}", cors(func(http.ResponseWriter, *http.Request) {}))

	mux.HandleFunc("POST /oauth/register", cors(func(w http.ResponseWriter, r *http.Request) {
		var req RegistrationRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, &Error{Code: "invalid_client_metadata", Description: "request body must be JSON"})
			return
		}
		resp, err := s.Register(r.Context(), req)
		if err != nil {
			writeOAuthError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, resp)
	}))

	mux.HandleFunc("GET /oauth/authorize", func(w http.ResponseWriter, r *http.Request) {
		req := AuthorizeRequestFrom(r.URL.Query())
		if _, err := s.Validate(r.Context(), req); err != nil {
			var oe *Error
			if errors.As(err, &oe) {
				http.Redirect(w, r, ErrorRedirect(req, oe), http.StatusFound)
				return
			}
			http.Error(w, "This app isn't registered with this server, or its redirect address doesn't match. Reconnect it from the app.", http.StatusBadRequest)
			return
		}
		u, err := user(r)
		if err != nil {
			http.Error(w, "something went wrong", http.StatusInternalServerError)
			return
		}
		if u == nil {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
			return
		}
		http.Redirect(w, r, consentPath+"?"+r.URL.RawQuery, http.StatusFound)
	})

	mux.HandleFunc("POST /oauth/token", cors(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		if err := r.ParseForm(); err != nil {
			writeJSON(w, http.StatusBadRequest, &Error{Code: "invalid_request", Description: "expected a form-encoded body"})
			return
		}
		req := TokenRequest{
			GrantType: r.PostForm.Get("grant_type"), Code: r.PostForm.Get("code"), RedirectURI: r.PostForm.Get("redirect_uri"),
			ClientID: r.PostForm.Get("client_id"), ClientSecret: r.PostForm.Get("client_secret"),
			CodeVerifier: r.PostForm.Get("code_verifier"), RefreshToken: r.PostForm.Get("refresh_token"),
		}
		if id, secret, ok := r.BasicAuth(); ok {
			req.ClientID, req.ClientSecret = id, secret
		}
		resp, err := s.Token(r.Context(), req)
		if err != nil {
			writeOAuthError(w, err)
			return
		}
		w.Header().Set("Pragma", "no-cache")
		writeJSON(w, http.StatusOK, resp)
	}))
}

// cors lets browser-based MCP clients use the public protocol endpoints. They
// carry no cookies, so allowing any origin is safe.
func cors(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Mcp-Protocol-Version")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeOAuthError(w http.ResponseWriter, err error) {
	var oe *Error
	if errors.As(err, &oe) {
		status := http.StatusBadRequest
		if oe.Code == "invalid_client" {
			status = http.StatusUnauthorized
		}
		writeJSON(w, status, oe)
		return
	}
	writeJSON(w, http.StatusInternalServerError, &Error{Code: "server_error"})
}

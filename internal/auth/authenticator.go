package auth

import (
	"net/http"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

// Authenticator identifies the user behind a request, returning nil when the
// request is anonymous.
type Authenticator interface {
	Authenticate(r *http.Request) (*domain.User, error)
}

type AuthenticatorFunc func(r *http.Request) (*domain.User, error)

func (f AuthenticatorFunc) Authenticate(r *http.Request) (*domain.User, error) { return f(r) }

// Chain tries each authenticator in order and returns the first user found.
func Chain(as ...Authenticator) Authenticator {
	return AuthenticatorFunc(func(r *http.Request) (*domain.User, error) {
		for _, a := range as {
			u, err := a.Authenticate(r)
			if err != nil || u != nil {
				return u, err
			}
		}
		return nil, nil
	})
}

func (s *Sessions) Authenticate(r *http.Request) (*domain.User, error) { return s.User(r) }

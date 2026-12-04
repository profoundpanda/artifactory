package google

import (
	"errors"
	"testing"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/settings"
)

func TestCheckHostedDomain(t *testing.T) {
	s := settings.Settings{AllowedDomains: []string{"acme.com"}}
	cases := []struct {
		email, hd string
		ok        bool
	}{
		{"ada@acme.com", "acme.com", true},
		{"ada@ACME.com", "acme.com", true},
		{"ada@acme.com", "", false},
		{"ada@acme.com", "other.com", false},
		{"guest@gmail.com", "", true},
		{"guest@partner.com", "partner.com", true},
	}
	for _, c := range cases {
		err := checkHostedDomain(s, c.email, c.hd)
		if c.ok && err != nil {
			t.Errorf("%s hd=%q: unexpected error %v", c.email, c.hd, err)
		}
		if !c.ok && !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("%s hd=%q: want forbidden, got %v", c.email, c.hd, err)
		}
	}
}

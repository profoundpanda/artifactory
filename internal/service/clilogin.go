package service

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

const cliLoginTTL = 10 * time.Minute

// CLILogins pairs a terminal with a browser: the CLI shows a code, the person
// approves it while signed in, and the CLI collects an API key by polling.
type CLILogins struct {
	keys *Keys

	mu      sync.Mutex
	pending map[string]*cliLogin
}

type cliLogin struct {
	key     *CreatedKey
	user    *domain.User
	expires time.Time
}

func NewCLILogins(k *Keys) *CLILogins { return &CLILogins{keys: k, pending: map[string]*cliLogin{}} }

func (s *CLILogins) Approve(ctx context.Context, actor *domain.User, code, device string) error {
	if actor == nil {
		return domain.ErrUnauthorized
	}
	if len(code) < 16 {
		return domain.NewError(domain.ErrInvalid, "invalid login code")
	}
	label := "CLI"
	if device = strings.TrimSpace(device); device != "" {
		label = "CLI on " + device
	}
	key, err := s.keys.Create(ctx, actor, label, 0)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweep()
	s.pending[code] = &cliLogin{key: key, user: actor, expires: time.Now().Add(cliLoginTTL)}
	return nil
}

// Collect returns the approved key once, or nil while approval is pending.
func (s *CLILogins) Collect(code string) (*CreatedKey, *domain.User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweep()
	l, ok := s.pending[code]
	if !ok {
		return nil, nil
	}
	delete(s.pending, code)
	return l.key, l.user
}

func (s *CLILogins) sweep() {
	now := time.Now()
	for k, l := range s.pending {
		if now.After(l.expires) {
			delete(s.pending, k)
		}
	}
}

package auth

import (
	"sync"
	"time"
)

// Nonces remembers identifiers for a bounded time so one-time tokens can't be
// replayed. State is in memory, which is sufficient for a single-process server.
type Nonces struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

func NewNonces() *Nonces { return &Nonces{seen: map[string]time.Time{}} }

// Use reports true the first time id is presented within ttl.
func (n *Nonces) Use(id string, ttl time.Duration) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	now := time.Now()
	for k, exp := range n.seen {
		if now.After(exp) {
			delete(n.seen, k)
		}
	}
	if _, ok := n.seen[id]; ok {
		return false
	}
	n.seen[id] = now.Add(ttl)
	return true
}

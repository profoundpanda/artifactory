package service

import (
	"sync"
	"time"
)

// Activity remembers when each person's assistant last called a tool, so the
// Connect page can confirm that a connection works.
type Activity struct {
	mu   sync.Mutex
	last map[string]Seen
}

type Seen struct {
	At   time.Time `json:"at"`
	Tool string    `json:"tool"`
}

func NewActivity() *Activity { return &Activity{last: map[string]Seen{}} }

func (a *Activity) Record(userID, tool string) {
	a.mu.Lock()
	a.last[userID] = Seen{At: time.Now(), Tool: tool}
	a.mu.Unlock()
}

func (a *Activity) LastSeen(userID string) (Seen, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, ok := a.last[userID]
	return s, ok
}

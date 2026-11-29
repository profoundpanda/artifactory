package appdata

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

// Level says who may perform an operation on a collection.
type Level string

const (
	LevelViewer Level = "viewer"
	LevelMember Level = "member"
	LevelOwn    Level = "own"
	LevelEditor Level = "editor"
	LevelOwner  Level = "owner"
)

func (l Level) valid() bool {
	switch l {
	case LevelViewer, LevelMember, LevelOwn, LevelEditor, LevelOwner:
		return true
	}
	return false
}

type Rules struct {
	Read   Level `json:"read"`
	Create Level `json:"create"`
	Update Level `json:"update"`
	Delete Level `json:"delete"`
}

var DefaultRules = Rules{Read: LevelViewer, Create: LevelMember, Update: LevelOwn, Delete: LevelOwn}

type Config struct {
	Collections map[string]Rules `json:"collections"`
}

// ParseConfig reads the data section of an artifact's postview.json.
func ParseConfig(raw json.RawMessage) (*Config, error) {
	cfg := &Config{Collections: map[string]Rules{}}
	if len(raw) == 0 {
		return cfg, nil
	}
	var parsed struct {
		Collections map[string]Rules `json:"collections"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, domain.NewError(domain.ErrInvalid, "postview.json: "+err.Error())
	}
	for name, r := range parsed.Collections {
		if !validCollection(name) {
			return nil, domain.NewError(domain.ErrInvalid, fmt.Sprintf("postview.json: invalid collection name %q", name))
		}
		r = r.withDefaults()
		for _, l := range []Level{r.Read, r.Create, r.Update, r.Delete} {
			if !l.valid() {
				return nil, domain.NewError(domain.ErrInvalid, fmt.Sprintf("postview.json: %q is not a level (use viewer, member, own, editor or owner)", l))
			}
		}
		cfg.Collections[name] = r
	}
	return cfg, nil
}

func (r Rules) withDefaults() Rules {
	if r.Read == "" {
		r.Read = DefaultRules.Read
	}
	if r.Create == "" {
		r.Create = DefaultRules.Create
	}
	if r.Update == "" {
		r.Update = DefaultRules.Update
	}
	if r.Delete == "" {
		r.Delete = DefaultRules.Delete
	}
	return r
}

func (c *Config) Rules(collection string) Rules {
	if r, ok := c.Collections[collection]; ok {
		return r
	}
	return DefaultRules
}

var (
	collectionPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)
	docIDPattern      = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

func validCollection(name string) bool { return collectionPattern.MatchString(name) }

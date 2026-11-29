// Package credentials stores the CLI's server address and API key.
package credentials

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type Credentials struct {
	Server string `json:"server"`
	APIKey string `json:"apiKey"`
	Email  string `json:"email,omitempty"`
}

var ErrNotLoggedIn = errors.New("not signed in: run `postview login --server https://your-postview`")

// Load reads saved credentials. POSTVIEW_SERVER and POSTVIEW_API_KEY override
// them, which is how CI uses the CLI.
func Load() (*Credentials, error) {
	c := &Credentials{}
	if p, err := path(); err == nil {
		if data, err := os.ReadFile(p); err == nil {
			if err := json.Unmarshal(data, c); err != nil {
				return nil, err
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	if v := os.Getenv("POSTVIEW_SERVER"); v != "" {
		c.Server = v
	}
	if v := os.Getenv("POSTVIEW_API_KEY"); v != "" {
		c.APIKey = v
	}
	if c.Server == "" || c.APIKey == "" {
		return c, ErrNotLoggedIn
	}
	return c, nil
}

func Save(c *Credentials) error {
	p, err := path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(data, '\n'), 0o600)
}

func Remove() error {
	p, err := path()
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "postview", "credentials.json"), nil
}

package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	BaseURL       *url.URL
	ContentDomain string
	DataDir       string
	ListenAddr    string
	// InternalListenAddr serves endpoints meant only for the reverse proxy, such as
	// the on-demand TLS check. Empty disables it.
	InternalListenAddr string
	Secret             string
	DevLogin           bool
	// OfficeConverter is the LibreOffice binary used for deck previews; "off" disables them.
	OfficeConverter string

	GoogleClientID     string
	GoogleClientSecret string
}

func (c *Config) Secure() bool { return c.BaseURL.Scheme == "https" }

func (c *Config) BaseHost() string { return c.BaseURL.Host }

func (c *Config) ContentOrigin(slug string) string {
	return c.BaseURL.Scheme + "://" + slug + "." + c.ContentDomain
}

func (c *Config) URL(path string) string {
	return strings.TrimSuffix(c.BaseURL.String(), "/") + path
}

// IsLocal reports whether the instance only serves loopback hosts, which is the
// one situation where the development sign-in provider may be enabled.
func (c *Config) IsLocal() bool {
	h := c.BaseURL.Hostname()
	return h == "localhost" || h == "127.0.0.1" || strings.HasSuffix(h, ".localhost")
}

type Getenv func(string) string

func FromEnv() (*Config, error) { return Load(os.Getenv) }

func Load(getenv Getenv) (*Config, error) {
	get := func(key, fallback string) string {
		if v := strings.TrimSpace(getenv("POSTVIEW_" + key)); v != "" {
			return v
		}
		return fallback
	}

	rawBase := get("BASE_URL", "http://localhost:8080")
	base, err := url.Parse(strings.TrimSuffix(rawBase, "/"))
	if err != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") {
		return nil, fmt.Errorf("POSTVIEW_BASE_URL must be an absolute http(s) URL, got %q", rawBase)
	}
	if base.Path != "" {
		return nil, fmt.Errorf("POSTVIEW_BASE_URL must not contain a path, got %q", rawBase)
	}

	contentDomain := get("CONTENT_DOMAIN", defaultContentDomain(base))
	if strings.Contains(contentDomain, "/") {
		return nil, fmt.Errorf("POSTVIEW_CONTENT_DOMAIN must be a bare host, got %q", contentDomain)
	}
	if strings.HasSuffix(strings.ToLower(base.Host), "."+strings.ToLower(contentDomain)) {
		return nil, fmt.Errorf("the base URL host must not be a subdomain of POSTVIEW_CONTENT_DOMAIN, or it would collide with artifact hosts")
	}

	devLogin, _ := strconv.ParseBool(get("DEV_LOGIN", "false"))

	cfg := &Config{
		BaseURL:            base,
		ContentDomain:      strings.ToLower(contentDomain),
		DataDir:            get("DATA_DIR", "./data"),
		ListenAddr:         get("LISTEN", ":8080"),
		InternalListenAddr: get("INTERNAL_LISTEN", ""),
		Secret:             get("SECRET", ""),
		DevLogin:           devLogin,
		OfficeConverter:    get("OFFICE_CONVERTER", ""),
		GoogleClientID:     get("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: get("GOOGLE_CLIENT_SECRET", ""),
	}
	if cfg.DevLogin && !cfg.IsLocal() {
		return nil, fmt.Errorf("POSTVIEW_DEV_LOGIN is only allowed when POSTVIEW_BASE_URL is a localhost address")
	}
	return cfg, nil
}

func defaultContentDomain(base *url.URL) string {
	if port := base.Port(); port != "" {
		return "localhost:" + port
	}
	return "localhost"
}

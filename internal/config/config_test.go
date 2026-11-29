package config

import "testing"

func env(m map[string]string) Getenv { return func(k string) string { return m[k] } }

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseURL.String() != "http://localhost:8080" || cfg.ContentDomain != "localhost:8080" {
		t.Fatalf("unexpected defaults: %s %s", cfg.BaseURL, cfg.ContentDomain)
	}
	if got := cfg.ContentOrigin("deck"); got != "http://deck.localhost:8080" {
		t.Fatalf("content origin = %s", got)
	}
}

func TestLoadRejectsBadValues(t *testing.T) {
	cases := []map[string]string{
		{"POSTVIEW_BASE_URL": "artifacts.example.com"},
		{"POSTVIEW_BASE_URL": "https://example.com/app"},
		{"POSTVIEW_BASE_URL": "https://a.example.com", "POSTVIEW_CONTENT_DOMAIN": "example.com"},
		{"POSTVIEW_BASE_URL": "https://a.example.com", "POSTVIEW_CONTENT_DOMAIN": "x.com", "POSTVIEW_DEV_LOGIN": "true"},
	}
	for _, c := range cases {
		if _, err := Load(env(c)); err == nil {
			t.Errorf("expected error for %v", c)
		}
	}
}

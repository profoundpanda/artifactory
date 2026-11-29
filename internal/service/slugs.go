package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"regexp"
	"strings"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store"
)

var (
	slugPattern   = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	nonSlugChars  = regexp.MustCompile(`[^a-z0-9]+`)
	reservedSlugs = map[string]bool{ProbeSlug: true, "www": true, "api": true, "app": true, "admin": true, "static": true, "assets": true, "mail": true, "mcp": true}
)

func ValidateSlug(slug string) error {
	if !slugPattern.MatchString(slug) || strings.Contains(slug, "--") {
		return domain.NewError(domain.ErrInvalid, "a link name may use lowercase letters, numbers and single hyphens, up to 63 characters")
	}
	if reservedSlugs[slug] {
		return domain.NewError(domain.ErrInvalid, fmt.Sprintf("%q is reserved; choose another link name", slug))
	}
	return nil
}

func Slugify(title string) string {
	s := strings.Trim(nonSlugChars.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-")
	}
	if s == "" || reservedSlugs[s] {
		s = "artifact"
	}
	return s
}

func uniqueSlug(ctx context.Context, st store.Artifacts, base string) (string, error) {
	for i := 1; i <= 20; i++ {
		candidate := base
		if i > 1 {
			candidate = fmt.Sprintf("%s-%d", base, i)
		}
		taken, err := st.SlugTaken(ctx, candidate)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
	}
	return base + "-" + strings.ToLower(rand.Text()[:6]), nil
}

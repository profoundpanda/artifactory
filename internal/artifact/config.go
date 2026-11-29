package artifact

import (
	"bytes"
	"context"
	"encoding/json"
	"regexp"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

// ConfigFile optionally declares an artifact's data collections and their permissions.
const ConfigFile = "postview.json"

var inlineConfig = regexp.MustCompile(`(?is)<script[^>]+type=["']application/postview\+json["'][^>]*>(.*?)</script>`)

// extractConfig reads postview.json from the upload, or an inline config block
// from html, and validates that it is a JSON object.
func extractConfig(ctx context.Context, in Input, html []byte) (json.RawMessage, error) {
	var raw []byte
	if f, ok := find(in.Files, ConfigFile); ok {
		b, err := in.Read(ctx, f)
		if err != nil {
			return nil, err
		}
		raw = b
	} else if m := inlineConfig.FindSubmatch(html); m != nil {
		raw = m[1]
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, domain.NewError(domain.ErrInvalid, ConfigFile+" must be a JSON object: "+err.Error())
	}
	return json.RawMessage(raw), nil
}

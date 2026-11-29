package artifact

import (
	"fmt"
	"html"
	"html/template"
	"net/url"
)

// htmlf formats trusted markup, escaping every argument as text. Path-like
// arguments are additionally URL-escaped by pathEscape at the call site.
func htmlf(format string, args ...string) template.HTML {
	escaped := make([]any, len(args))
	for i, a := range args {
		escaped[i] = html.EscapeString(a)
	}
	return template.HTML(fmt.Sprintf(format, escaped...))
}

func pathEscape(p string) string { return (&url.URL{Path: p}).EscapedPath() }

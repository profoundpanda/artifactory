package artifact

import (
	"bytes"
	"html/template"
)

var pageTemplate = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<style>
:root{color-scheme:light dark;--fg:#18181b;--muted:#71717a;--bg:#fff;--line:#e4e4e7;--code:#f4f4f5}
@media (prefers-color-scheme:dark){:root{--fg:#f4f4f5;--muted:#a1a1aa;--bg:#09090b;--line:#27272a;--code:#18181b}}
html,body{margin:0;background:var(--bg);color:var(--fg);font:16px/1.6 ui-sans-serif,system-ui,-apple-system,"Segoe UI",sans-serif}
{{.Style}}
</style>
{{.Head}}
</head>
<body>
{{.Body}}
</body>
</html>
`))

type pageData struct {
	Title string
	Style template.CSS
	Head  template.HTML
	Body  template.HTML
}

func renderPage(d pageData) []byte {
	var buf bytes.Buffer
	pageTemplate.Execute(&buf, d)
	return buf.Bytes()
}

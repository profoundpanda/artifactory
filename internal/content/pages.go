package content

import (
	"html/template"
	"net/http"
)

var pages = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<style>
:root{color-scheme:light dark}
body{margin:0;min-height:100vh;display:grid;place-items:center;font:15px/1.5 ui-sans-serif,system-ui,-apple-system,"Segoe UI",sans-serif;background:#fafafa;color:#18181b}
@media (prefers-color-scheme:dark){body{background:#09090b;color:#f4f4f5}.card{background:#18181b!important;border-color:#27272a!important}input{background:#09090b!important;color:inherit;border-color:#3f3f46!important}}
.card{width:min(380px,calc(100vw - 32px));box-sizing:border-box;padding:28px;border:1px solid #e4e4e7;border-radius:10px;background:#fff}
h1{font-size:18px;margin:0 0 8px}p{margin:0 0 16px;color:#71717a}a{color:#0e7c6b}
input{width:100%;box-sizing:border-box;font:inherit;padding:9px 11px;border:1px solid #d4d4d8;border-radius:6px;margin-bottom:10px}
button{width:100%;font:inherit;font-weight:500;padding:9px;border:0;border-radius:6px;background:#0e7c6b;color:#fff;cursor:pointer}
.error{color:#b91c1c}
</style></head><body><main class="card">
<h1>{{.Heading}}</h1>
{{if .Password}}
<p>Enter the password to open this artifact.</p>
{{if .Error}}<p class="error">{{.Error}}</p>{{end}}
<form method="post" action="/_pv/unlock"><input type="hidden" name="to" value="{{.To}}">
<input type="password" name="password" placeholder="Password" required autofocus autocomplete="current-password"><button>Open</button></form>
{{else}}<p>{{.Body}}</p>{{end}}
</main></body></html>`))

type pageData struct {
	Title, Heading, To, Error string
	Body                      template.HTML
	Password                  bool
}

func renderMessage(w http.ResponseWriter, status int, heading string, body template.HTML) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	pages.Execute(w, pageData{Title: heading, Heading: heading, Body: body})
}

func renderPassword(w http.ResponseWriter, status int, title, to, errMsg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	pages.Execute(w, pageData{Title: title, Heading: title, To: to, Error: errMsg, Password: true})
}

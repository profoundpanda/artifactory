package artifact

import (
	"bytes"
	"context"
	"html/template"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

type Markdown struct{}

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.Footnote),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
)

func (Markdown) Name() string { return "markdown" }

func (Markdown) Detect(files []File) bool {
	_, ok := single(files, ".md", ".markdown")
	return ok
}

func (Markdown) Build(ctx context.Context, in Input) (*Output, error) {
	f, _ := single(in.Files, ".md", ".markdown")
	src, err := in.Read(ctx, f)
	if err != nil {
		return nil, err
	}
	var body bytes.Buffer
	if err := md.Convert(src, &body); err != nil {
		return nil, err
	}
	out := NewOutput()
	out.Keep(f, "source.md")
	out.Generated["index.html"] = renderPage(pageData{
		Title: titleOr(in.Title, baseName(f.Path)),
		Style: markdownStyle,
		Body:  template.HTML(`<article>` + body.String() + `</article>`),
	})
	return out, nil
}

const markdownStyle = `article{max-width:72ch;margin:0 auto;padding:48px 20px 96px}
h1,h2,h3{line-height:1.25;margin:1.6em 0 .6em}h1{font-size:2rem;margin-top:0}
a{color:#0e7c6b}img{max-width:100%}hr{border:0;border-top:1px solid var(--line);margin:2em 0}
code{font:.9em ui-monospace,SFMono-Regular,Menlo,monospace;background:var(--code);padding:.1em .35em;border-radius:4px}
pre{background:var(--code);padding:14px 16px;border-radius:8px;overflow:auto}pre code{background:none;padding:0}
blockquote{margin:0;padding-left:16px;border-left:3px solid var(--line);color:var(--muted)}
table{border-collapse:collapse;display:block;overflow-x:auto}th,td{border:1px solid var(--line);padding:6px 10px;text-align:left}`

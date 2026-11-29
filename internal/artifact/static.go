package artifact

import (
	"context"
	"strings"
)

type Site struct{}

func (Site) Name() string { return "site" }

func (Site) Detect(files []File) bool {
	_, ok := find(files, "index.html")
	return ok && len(files) > 1
}

func (Site) Build(ctx context.Context, in Input) (*Output, error) {
	out := NewOutput()
	for _, f := range in.Files {
		if f.Path != ConfigFile {
			out.Keep(f, f.Path)
		}
	}
	index, _ := find(in.Files, "index.html")
	html, err := in.Read(ctx, index)
	if err != nil {
		return nil, err
	}
	if out.DataConfig, err = extractConfig(ctx, in, html); err != nil {
		return nil, err
	}
	return out, nil
}

type HTML struct{}

func (HTML) Name() string { return "html" }

func (HTML) Detect(files []File) bool {
	_, ok := single(files, ".html", ".htm")
	return ok
}

func (HTML) Build(ctx context.Context, in Input) (*Output, error) {
	f, _ := single(in.Files, ".html", ".htm")
	html, err := in.Read(ctx, f)
	if err != nil {
		return nil, err
	}
	out := NewOutput()
	out.Keep(f, "index.html")
	if out.DataConfig, err = extractConfig(ctx, in, html); err != nil {
		return nil, err
	}
	return out, nil
}

type Image struct{}

var imageExts = []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".svg"}

func (Image) Name() string { return "image" }

func (Image) Detect(files []File) bool {
	_, ok := single(files, imageExts...)
	return ok
}

func (Image) Build(_ context.Context, in Input) (*Output, error) {
	f, _ := single(in.Files, imageExts...)
	name := baseName(f.Path)
	out := NewOutput()
	out.Keep(f, name)
	out.Generated["index.html"] = renderPage(pageData{
		Title: titleOr(in.Title, name),
		Style: `body{display:grid;place-items:center;min-height:100vh}img{max-width:100%;max-height:100vh;object-fit:contain}`,
		Body:  htmlf(`<img src="%s" alt="%s">`, pathEscape(name), titleOr(in.Title, name)),
	})
	return out, nil
}

func baseName(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func titleOr(title, fallback string) string {
	if strings.TrimSpace(title) != "" {
		return title
	}
	return fallback
}

package artifact

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

type memSource map[string][]byte

func (m memSource) Read(_ context.Context, hash string) ([]byte, error) {
	b, ok := m[hash]
	if !ok {
		return nil, errors.New("missing")
	}
	return b, nil
}

func input(files map[string]string) Input {
	src := memSource{}
	var fs []File
	for p, body := range files {
		h := sha256.Sum256([]byte(body))
		hash := hex.EncodeToString(h[:])
		src[hash] = []byte(body)
		fs = append(fs, File{Path: p, Hash: hash, Size: int64(len(body))})
	}
	SortFiles(fs)
	return Input{Title: "Test", Files: fs, Source: src}
}

func registry() *Registry {
	return NewRegistry(Site{}, HTML{}, React{ImportMap: map[string]string{"react": "/r.js", "react-dom/client": "/rdc.js", "lucide-react": "/l.js"}}, Markdown{}, Image{})
}

func TestDetect(t *testing.T) {
	cases := map[string]map[string]string{
		"site":     {"index.html": "<h1>x</h1>", "app.js": ""},
		"html":     {"Report.html": "<h1>x</h1>"},
		"react":    {"Tracker.jsx": "export default () => null"},
		"markdown": {"notes.md": "# hi"},
		"image":    {"logo.png": "png"},
	}
	for want, files := range cases {
		k, err := registry().Resolve(input(files).Files, "")
		if err != nil || k.Name() != want {
			t.Errorf("%v: got %v %v, want %s", files, k, err, want)
		}
	}
	if _, err := registry().Resolve(input(map[string]string{"data.bin": "x"}).Files, ""); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("expected unsupported, got %v", err)
	}
}

func TestReactBuild(t *testing.T) {
	in := input(map[string]string{
		"Tracker.jsx": `import { useState } from "react"; import { Check } from "lucide-react"; import { label } from "./util";
export default function App() { const [n, set] = useState(0); return <button onClick={() => set(n + 1)}><Check />{label} {n}</button> }`,
		"util.js": `export const label = "Done";`,
	})
	out, err := React{ImportMap: map[string]string{"react": "/r.js", "react-dom/client": "/rdc.js", "react/jsx-runtime": "/j.js", "lucide-react": "/l.js"}}.Build(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	js := string(out.Generated["app.js"])
	if !strings.Contains(js, `from"react"`) && !strings.Contains(js, `from "react"`) {
		t.Fatalf("react should stay external: %s", js)
	}
	if !strings.Contains(js, "Done") {
		t.Fatal("local import should be bundled")
	}
	if !strings.Contains(string(out.Generated["index.html"]), `"react":"/r.js"`) {
		t.Fatal("index.html should carry the import map")
	}
}

func TestReactRejectsUnknownImport(t *testing.T) {
	in := input(map[string]string{"A.jsx": `import x from "left-pad"; export default () => x`})
	_, err := React{ImportMap: map[string]string{"react": "/r.js", "react-dom/client": "/c.js"}}.Build(context.Background(), in)
	if err == nil || !strings.Contains(err.Error(), "left-pad") {
		t.Fatalf("expected unsupported import error, got %v", err)
	}
}

func TestCleanPath(t *testing.T) {
	for _, bad := range []string{"../x", "_pv/sdk.js", "", "/"} {
		if _, err := CleanPath(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
	if p, _ := CleanPath("a\\b/./c.html"); p != "a/b/c.html" {
		t.Fatalf("got %q", p)
	}
}

func TestConfigExtraction(t *testing.T) {
	in := input(map[string]string{"page.html": `<script type="application/postview+json">{"collections":{"tasks":{"update":"member"}}}</script>`})
	out, err := HTML{}.Build(context.Background(), in)
	if err != nil || !strings.Contains(string(out.DataConfig), "tasks") {
		t.Fatalf("inline config: %s %v", out.DataConfig, err)
	}
	bad := input(map[string]string{"page.html": "<p>", "postview.json": "[1]"})
	if _, err := (HTML{}).Build(context.Background(), bad); err == nil {
		t.Fatal("non-object config must fail")
	}
}

package artifact

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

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
	return NewRegistry(Site{}, HTML{}, React{ImportMap: map[string]string{"react": "/r.js", "react-dom/client": "/rdc.js", "lucide-react": "/l.js"}}, Markdown{}, PDF{}, Sheet{}, Slides{}, Image{})
}

func TestDetect(t *testing.T) {
	cases := map[string]map[string]string{
		"site":     {"index.html": "<h1>x</h1>", "app.js": ""},
		"html":     {"Report.html": "<h1>x</h1>"},
		"react":    {"Tracker.jsx": "export default () => null"},
		"markdown": {"notes.md": "# hi"},
		"image":    {"logo.png": "png"},
		"pdf":      {"report.pdf": "%PDF"},
		"sheet":    {"budget.xlsx": "x"},
		"slides":   {"deck.pptx": "x"},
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

func TestSheetBuildFromCSVAndXLSX(t *testing.T) {
	out, err := Sheet{}.Build(context.Background(), input(map[string]string{"budget.csv": "\xef\xbb\xbfItem,Cost\nVenue,\"1,200\"\n"}))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out.Generated["sheets.json"]); !strings.Contains(got, `["Venue","1,200"]`) {
		t.Fatalf("csv rows: %s", got)
	}

	wb := excelize.NewFile()
	wb.SetCellValue("Sheet1", "A1", "Region")
	wb.SetCellValue("Sheet1", "B1", 42)
	wb.NewSheet("Hidden")
	wb.SetSheetVisible("Hidden", false)
	buf, _ := wb.WriteToBuffer()
	out, err = Sheet{}.Build(context.Background(), input(map[string]string{"q3.xlsx": buf.String()}))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out.Generated["sheets.json"])
	if !strings.Contains(got, `["Region","42"]`) || strings.Contains(got, "Hidden") {
		t.Fatalf("xlsx: %s", got)
	}
	if !strings.Contains(string(out.Generated["index.html"]), `data-download="q3.xlsx"`) {
		t.Fatal("viewer page should link the original for download")
	}
}

type fakeConverter struct{ err error }

func (f fakeConverter) ToPDF(context.Context, string, []byte) ([]byte, error) {
	return []byte("%PDF"), f.err
}

func TestSlidesWithAndWithoutConverter(t *testing.T) {
	in := input(map[string]string{"Pitch.pptx": "not really a zip"})
	out, err := Slides{Converter: fakeConverter{}}.Build(context.Background(), in)
	if err != nil || out.Generated["slides.pdf"] == nil || !strings.Contains(string(out.Generated["index.html"]), `data-mode="slides"`) {
		t.Fatalf("converted deck: %v", err)
	}
	out, err = Slides{}.Build(context.Background(), in)
	if err != nil || !strings.Contains(string(out.Generated["index.html"]), "Download Pitch.pptx") {
		t.Fatalf("download fallback: %v", err)
	}
}

package artifact

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"html/template"
	"io"
	"log/slog"
	"path"
	"sort"
	"strings"

	"github.com/xuri/excelize/v2"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

const viewerStyle = `body{margin:0}`

func viewerPage(title, script string, attrs map[string]string) []byte {
	var b strings.Builder
	b.WriteString(`<main id="viewer"`)
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.WriteString(` data-` + k + `="` + template.HTMLEscapeString(attrs[k]) + `"`)
	}
	b.WriteString(`></main><script type="module" src="/_pv/runtime/viewers/` + script + `"></script>`)
	return renderPage(pageData{Title: title, Style: viewerStyle, Body: template.HTML(b.String())})
}

type PDF struct{}

func (PDF) Name() string { return "pdf" }

func (PDF) Detect(files []File) bool {
	_, ok := single(files, ".pdf")
	return ok
}

func (PDF) Build(_ context.Context, in Input) (*Output, error) {
	f, _ := single(in.Files, ".pdf")
	name := baseName(f.Path)
	out := NewOutput()
	out.Keep(f, name)
	title := titleOr(in.Title, strings.TrimSuffix(name, path.Ext(name)))
	out.Generated["index.html"] = viewerPage(title, "pdf.js", map[string]string{"src": pathEscape(name), "download": pathEscape(name), "title": title, "mode": "document"})
	return out, nil
}

// Sheet shows spreadsheets as read-only tables. Workbooks are converted to JSON
// when published, so viewers never parse untrusted files in the browser.
type Sheet struct{}

var sheetExts = []string{".xlsx", ".xlsm", ".csv", ".tsv"}

const (
	maxSheetRows = 5000
	maxSheetCols = 200
)

func (Sheet) Name() string { return "sheet" }

func (Sheet) Detect(files []File) bool {
	_, ok := single(files, sheetExts...)
	return ok
}

type sheetData struct {
	Name      string     `json:"name"`
	Rows      [][]string `json:"rows"`
	Truncated bool       `json:"truncated"`
}

func (Sheet) Build(ctx context.Context, in Input) (*Output, error) {
	f, _ := single(in.Files, sheetExts...)
	raw, err := in.Read(ctx, f)
	if err != nil {
		return nil, err
	}
	var sheets []sheetData
	switch ext := strings.ToLower(path.Ext(f.Path)); ext {
	case ".csv", ".tsv":
		sheets, err = readDelimited(raw, ext == ".tsv", strings.TrimSuffix(baseName(f.Path), ext))
	default:
		sheets, err = readWorkbook(raw)
	}
	if err != nil {
		return nil, domain.NewError(domain.ErrInvalid, "could not read the spreadsheet: "+err.Error())
	}
	data, err := json.Marshal(map[string]any{"sheets": sheets})
	if err != nil {
		return nil, err
	}
	name := baseName(f.Path)
	out := NewOutput()
	out.Keep(f, name)
	out.Generated["sheets.json"] = data
	title := titleOr(in.Title, strings.TrimSuffix(name, path.Ext(name)))
	out.Generated["index.html"] = viewerPage(title, "sheet.js", map[string]string{"src": "sheets.json", "download": pathEscape(name), "title": title})
	return out, nil
}

func readDelimited(raw []byte, tabs bool, name string) ([]sheetData, error) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	if tabs {
		r.Comma = '\t'
	}
	s := sheetData{Name: name, Rows: [][]string{}}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(s.Rows) == maxSheetRows {
			s.Truncated = true
			break
		}
		s.Rows = append(s.Rows, clip(rec, &s.Truncated))
	}
	return []sheetData{s}, nil
}

func readWorkbook(raw []byte) ([]sheetData, error) {
	wb, err := excelize.OpenReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer wb.Close()
	var out []sheetData
	for _, name := range wb.GetSheetList() {
		if visible, _ := wb.GetSheetVisible(name); !visible {
			continue
		}
		rows, err := wb.Rows(name)
		if err != nil {
			return nil, err
		}
		s := sheetData{Name: name, Rows: [][]string{}}
		for rows.Next() {
			if len(s.Rows) == maxSheetRows {
				s.Truncated = true
				break
			}
			cols, err := rows.Columns()
			if err != nil {
				rows.Close()
				return nil, err
			}
			s.Rows = append(s.Rows, clip(cols, &s.Truncated))
		}
		rows.Close()
		out = append(out, s)
	}
	return out, nil
}

func clip(row []string, truncated *bool) []string {
	if len(row) > maxSheetCols {
		*truncated = true
		return row[:maxSheetCols]
	}
	return row
}

// Converter turns office documents into PDF. Without one, decks are offered
// as downloads with a thumbnail.
type Converter interface {
	ToPDF(ctx context.Context, filename string, data []byte) ([]byte, error)
}

type Slides struct{ Converter Converter }

var slideExts = []string{".pptx", ".ppt", ".odp", ".key"}

func (Slides) Name() string { return "slides" }

func (Slides) Detect(files []File) bool {
	_, ok := single(files, slideExts...)
	return ok
}

func (k Slides) Build(ctx context.Context, in Input) (*Output, error) {
	f, _ := single(in.Files, slideExts...)
	raw, err := in.Read(ctx, f)
	if err != nil {
		return nil, err
	}
	name := baseName(f.Path)
	title := titleOr(in.Title, strings.TrimSuffix(name, path.Ext(name)))
	out := NewOutput()
	out.Keep(f, name)
	if k.Converter != nil {
		pdf, err := k.Converter.ToPDF(ctx, name, raw)
		if err == nil {
			out.Generated["slides.pdf"] = pdf
			out.Generated["index.html"] = viewerPage(title, "pdf.js", map[string]string{"src": "slides.pdf", "download": pathEscape(name), "title": title, "mode": "slides"})
			return out, nil
		}
		slog.Warn("deck conversion failed; publishing as a download", "file", name, "err", err)
	}
	thumb := ""
	if img := officeThumbnail(raw); img != nil {
		out.Generated["thumbnail.jpeg"] = img
		thumb = `<img src="thumbnail.jpeg" alt="First slide">`
	}
	out.Generated["index.html"] = renderPage(pageData{
		Title: title,
		Style: `main{max-width:720px;margin:0 auto;padding:48px 20px;text-align:center}img{max-width:100%;border:1px solid var(--line);border-radius:8px;margin:24px 0}a.button{display:inline-block;padding:10px 18px;border-radius:6px;background:#0e7c6b;color:#fff;text-decoration:none;font-weight:500}p{color:var(--muted)}`,
		Body: template.HTML(`<main><h1>` + template.HTMLEscapeString(title) + `</h1>` + thumb +
			`<p>This deck can't be previewed in the browser on this server.</p><a class="button" href="` + template.HTMLEscapeString(pathEscape(name)) + `" download>Download ` + template.HTMLEscapeString(name) + `</a></main>`),
	})
	return out, nil
}

// officeThumbnail returns the preview image Office embeds in many documents.
func officeThumbnail(raw []byte) []byte {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil
	}
	for _, f := range zr.File {
		if strings.EqualFold(f.Name, "docProps/thumbnail.jpeg") && f.UncompressedSize64 < 5<<20 {
			rc, err := f.Open()
			if err != nil {
				return nil
			}
			defer rc.Close()
			img, err := io.ReadAll(rc)
			if err != nil {
				return nil
			}
			return img
		}
	}
	return nil
}

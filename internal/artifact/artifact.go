// Package artifact turns uploaded files into something a browser can open. Each
// Kind recognises a shape of upload (a site, a single HTML page, a React
// component, a PDF...) and builds the files that get served.
package artifact

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

type File struct {
	Path string `json:"path"`
	Hash string `json:"hash"`
	Size int64  `json:"size"`
}

// Source reads uploaded file contents by hash.
type Source interface {
	Read(ctx context.Context, hash string) ([]byte, error)
}

type Input struct {
	Title  string
	Files  []File
	Source Source
}

func (in Input) Read(ctx context.Context, f File) ([]byte, error) { return in.Source.Read(ctx, f.Hash) }

// Output is what gets served: uploaded files kept (possibly under new paths)
// plus files the kind generated.
type Output struct {
	Kept       []File
	Generated  map[string][]byte
	DataConfig json.RawMessage
}

func NewOutput() *Output { return &Output{Generated: map[string][]byte{}} }

func (o *Output) Keep(f File, as string) { f.Path = as; o.Kept = append(o.Kept, f) }

type Kind interface {
	Name() string
	// Detect reports whether the upload has the shape this kind handles.
	Detect(files []File) bool
	Build(ctx context.Context, in Input) (*Output, error)
}

type Registry struct{ kinds []Kind }

// NewRegistry takes kinds in priority order; the first that detects an upload wins.
func NewRegistry(kinds ...Kind) *Registry { return &Registry{kinds: kinds} }

func (r *Registry) Get(name string) (Kind, bool) {
	for _, k := range r.kinds {
		if k.Name() == name {
			return k, true
		}
	}
	return nil, false
}

func (r *Registry) Names() []string {
	var out []string
	for _, k := range r.kinds {
		out = append(out, k.Name())
	}
	return out
}

// Resolve picks the kind for an upload, honouring an explicit choice.
func (r *Registry) Resolve(files []File, explicit string) (Kind, error) {
	if explicit != "" {
		k, ok := r.Get(explicit)
		if !ok {
			return nil, domain.NewError(domain.ErrInvalid, fmt.Sprintf("unknown artifact kind %q; expected one of %s", explicit, strings.Join(r.Names(), ", ")))
		}
		return k, nil
	}
	for _, k := range r.kinds {
		if k.Detect(files) {
			return k, nil
		}
	}
	return nil, domain.NewError(domain.ErrInvalid, "unsupported upload: publish an HTML page, a React component (.jsx/.tsx), a folder with index.html, Markdown, a PDF, a spreadsheet, a deck or an image")
}

// CleanPath normalises an uploaded path and rejects anything that escapes the root.
func CleanPath(p string) (string, error) {
	p = strings.ReplaceAll(p, "\\", "/")
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return "", domain.NewError(domain.ErrInvalid, fmt.Sprintf("invalid file path %q", p))
		}
	}
	clean := strings.TrimPrefix(path.Clean("/"+p), "/")
	if clean == "" || clean == "." || strings.HasPrefix(clean, "..") || strings.HasPrefix(clean, "_pv/") || clean == "_pv" {
		return "", domain.NewError(domain.ErrInvalid, fmt.Sprintf("invalid file path %q", p))
	}
	return clean, nil
}

// StripCommonDir removes a single top-level folder shared by every file, which is
// how uploaded folders and zip files usually arrive.
func StripCommonDir(files []File) []File {
	if len(files) == 0 {
		return files
	}
	first, _, ok := strings.Cut(files[0].Path, "/")
	if !ok {
		return files
	}
	prefix := first + "/"
	for _, f := range files {
		if !strings.HasPrefix(f.Path, prefix) {
			return files
		}
	}
	out := make([]File, len(files))
	for i, f := range files {
		out[i] = File{Path: strings.TrimPrefix(f.Path, prefix), Hash: f.Hash, Size: f.Size}
	}
	return out
}

func SortFiles(files []File) {
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
}

func single(files []File, exts ...string) (File, bool) {
	var content []File
	for _, f := range files {
		if f.Path != ConfigFile {
			content = append(content, f)
		}
	}
	if len(content) != 1 {
		return File{}, false
	}
	ext := strings.ToLower(path.Ext(content[0].Path))
	for _, e := range exts {
		if ext == e {
			return content[0], true
		}
	}
	return File{}, false
}

func find(files []File, p string) (File, bool) {
	for _, f := range files {
		if f.Path == p {
			return f, true
		}
	}
	return File{}, false
}

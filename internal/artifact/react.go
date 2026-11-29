package artifact

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"path"
	"sort"
	"strings"

	"github.com/evanw/esbuild/pkg/api"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

// React compiles a React component (the usual shape of a Claude artifact) into a
// page that imports the vendored runtime through an import map.
type React struct {
	// ImportMap maps the bare specifiers artifacts may import to runtime URLs.
	ImportMap map[string]string
	// Head is extra markup for every React page, such as the Tailwind runtime.
	Head template.HTML
}

func (React) Name() string { return "react" }

func (React) Detect(files []File) bool {
	_, ok := reactEntry(files)
	return ok
}

// reactEntry finds the component to mount: the only .jsx/.tsx file, or a
// conventional entry name when several are uploaded together.
func reactEntry(files []File) (File, bool) {
	if _, hasIndex := find(files, "index.html"); hasIndex {
		return File{}, false
	}
	var components []File
	for _, f := range files {
		if ext := strings.ToLower(path.Ext(f.Path)); ext == ".jsx" || ext == ".tsx" {
			components = append(components, f)
		}
	}
	if len(components) == 1 {
		return components[0], true
	}
	for _, name := range []string{"App.jsx", "App.tsx", "app.jsx", "app.tsx", "index.jsx", "index.tsx", "src/App.jsx", "src/App.tsx"} {
		if f, ok := find(files, name); ok {
			return f, true
		}
	}
	return File{}, false
}

func (k React) Build(ctx context.Context, in Input) (*Output, error) {
	entry, ok := reactEntry(in.Files)
	if !ok {
		return nil, domain.NewError(domain.ErrInvalid, "no React component found: upload a .jsx or .tsx file")
	}
	contents := map[string][]byte{}
	for _, f := range in.Files {
		b, err := in.Read(ctx, f)
		if err != nil {
			return nil, err
		}
		contents["/"+f.Path] = b
	}

	mount := fmt.Sprintf(`import App from %q;
import { createElement } from "react";
import { createRoot } from "react-dom/client";
createRoot(document.getElementById("root")).render(createElement(App));
`, "./"+entry.Path)

	result := api.Build(api.BuildOptions{
		Stdin:             &api.StdinOptions{Contents: mount, ResolveDir: "/", Sourcefile: "mount.jsx", Loader: api.LoaderJSX},
		Bundle:            true,
		Write:             false,
		Outdir:            "/out",
		EntryNames:        "app",
		Format:            api.FormatESModule,
		Target:            api.ES2020,
		JSX:               api.JSXAutomatic,
		MinifySyntax:      true,
		MinifyWhitespace:  true,
		MinifyIdentifiers: true,
		LegalComments:     api.LegalCommentsNone,
		Plugins:           []api.Plugin{k.uploadPlugin(contents)},
		LogLevel:          api.LogLevelSilent,
	})
	if len(result.Errors) > 0 {
		return nil, domain.NewError(domain.ErrInvalid, "could not compile "+entry.Path+": "+formatBuildErrors(result.Errors))
	}

	out := NewOutput()
	out.Keep(entry, "source/"+baseName(entry.Path))
	hasCSS := false
	for _, f := range result.OutputFiles {
		name := path.Base(f.Path)
		out.Generated[name] = f.Contents
		if strings.HasSuffix(name, ".css") {
			hasCSS = true
		}
	}
	importMap, _ := json.Marshal(map[string]any{"imports": k.ImportMap})
	head := template.HTML(`<script type="importmap">`+string(importMap)+`</script>`) + k.Head
	if hasCSS {
		head += `<link rel="stylesheet" href="app.css">`
	}
	out.Generated["index.html"] = renderPage(pageData{
		Title: titleOr(in.Title, strings.TrimSuffix(baseName(entry.Path), path.Ext(entry.Path))),
		Style: "#root{min-height:100vh}",
		Head:  head,
		Body:  `<div id="root"></div><script type="module" src="app.js"></script>`,
	})
	var err error
	if out.DataConfig, err = extractConfig(ctx, in, contents["/"+entry.Path]); err != nil {
		return nil, err
	}
	return out, nil
}

var loaders = map[string]api.Loader{
	".jsx": api.LoaderJSX, ".js": api.LoaderJSX, ".mjs": api.LoaderJSX,
	".tsx": api.LoaderTSX, ".ts": api.LoaderTS,
	".css": api.LoaderCSS, ".json": api.LoaderJSON,
	".png": api.LoaderDataURL, ".jpg": api.LoaderDataURL, ".jpeg": api.LoaderDataURL, ".gif": api.LoaderDataURL,
	".svg": api.LoaderDataURL, ".webp": api.LoaderDataURL,
}

func (k React) uploadPlugin(contents map[string][]byte) api.Plugin {
	return api.Plugin{
		Name: "postview-upload",
		Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: ".*"}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if strings.HasPrefix(args.Path, ".") || strings.HasPrefix(args.Path, "/") {
					base := args.ResolveDir
					if args.Importer != "" && args.Namespace == "upload" {
						base = path.Dir(args.Importer)
					}
					if resolved, ok := resolveUpload(contents, path.Join(base, args.Path)); ok {
						return api.OnResolveResult{Path: resolved, Namespace: "upload"}, nil
					}
					return api.OnResolveResult{}, fmt.Errorf("cannot find %q in the upload", args.Path)
				}
				if k.supported(args.Path) {
					return api.OnResolveResult{Path: args.Path, External: true}, nil
				}
				return api.OnResolveResult{}, fmt.Errorf("%q isn't available; supported packages are %s", args.Path, strings.Join(k.specifiers(), ", "))
			})
			b.OnLoad(api.OnLoadOptions{Filter: ".*", Namespace: "upload"}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				src := string(contents[args.Path])
				loader, ok := loaders[strings.ToLower(path.Ext(args.Path))]
				if !ok {
					loader = api.LoaderText
				}
				return api.OnLoadResult{Contents: &src, Loader: loader, ResolveDir: path.Dir(args.Path)}, nil
			})
		},
	}
}

func resolveUpload(contents map[string][]byte, p string) (string, bool) {
	candidates := []string{p}
	for _, ext := range []string{".jsx", ".tsx", ".js", ".ts", ".json", ".css"} {
		candidates = append(candidates, p+ext)
	}
	for _, ext := range []string{".jsx", ".tsx", ".js", ".ts"} {
		candidates = append(candidates, p+"/index"+ext)
	}
	for _, c := range candidates {
		if _, ok := contents[c]; ok {
			return c, true
		}
	}
	return "", false
}

func (k React) supported(spec string) bool {
	_, ok := k.ImportMap[spec]
	return ok
}

func (k React) specifiers() []string {
	var out []string
	for s := range k.ImportMap {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func formatBuildErrors(msgs []api.Message) string {
	var parts []string
	for i, m := range msgs {
		if i == 3 {
			parts = append(parts, fmt.Sprintf("and %d more", len(msgs)-3))
			break
		}
		if m.Location != nil {
			parts = append(parts, fmt.Sprintf("%s:%d:%d: %s", strings.TrimPrefix(m.Location.File, "upload:/"), m.Location.Line, m.Location.Column, m.Text))
		} else {
			parts = append(parts, m.Text)
		}
	}
	return strings.Join(parts, "; ")
}

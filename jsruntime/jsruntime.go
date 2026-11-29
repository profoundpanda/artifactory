// Package jsruntime embeds the browser libraries React artifacts can import
// (run `make runtime` to populate dist/). They are served at /_pv/runtime/.
package jsruntime

import (
	"embed"
	"encoding/json"
	"io/fs"
	"sort"
	"sync"
)

//go:embed all:dist
var dist embed.FS

func FS() fs.FS {
	sub, _ := fs.Sub(dist, "dist")
	return sub
}

type ImportMap struct {
	Imports map[string]string `json:"imports"`
}

var (
	once sync.Once
	im   ImportMap
)

// Map returns the import map for the vendored libraries. It is empty when the
// runtime has not been built.
func Map() ImportMap {
	once.Do(func() {
		im.Imports = map[string]string{}
		if b, err := fs.ReadFile(FS(), "importmap.json"); err == nil {
			json.Unmarshal(b, &im)
		}
	})
	return im
}

// Supported lists the bare module specifiers artifacts may import.
func Supported() []string {
	var out []string
	for k := range Map().Imports {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

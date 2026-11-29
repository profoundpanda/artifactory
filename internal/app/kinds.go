package app

import (
	"github.com/profoundpanda/postview-oss/internal/artifact"
	"github.com/profoundpanda/postview-oss/jsruntime"
)

// kinds lists artifact kinds in detection priority order.
func kinds() *artifact.Registry {
	return artifact.NewRegistry(
		artifact.Site{},
		artifact.HTML{},
		artifact.React{ImportMap: importMap(), Head: `<script src="/_pv/runtime/tailwind.js"></script>`},
		artifact.Markdown{},
		artifact.Image{},
	)
}

// importMap adds the Postview React bindings to the vendored libraries.
func importMap() map[string]string {
	m := map[string]string{"postview": "/_pv/postview-react.js"}
	for k, v := range jsruntime.Map().Imports {
		m[k] = v
	}
	return m
}

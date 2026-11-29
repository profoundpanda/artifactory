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
		artifact.React{ImportMap: jsruntime.Map().Imports, Head: `<script src="/_pv/runtime/tailwind.js"></script>`},
		artifact.Markdown{},
		artifact.Image{},
	)
}

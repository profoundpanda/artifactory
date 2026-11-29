package app

import (
	"log/slog"

	"github.com/profoundpanda/postview-oss/internal/artifact"
	"github.com/profoundpanda/postview-oss/internal/artifact/office"
	"github.com/profoundpanda/postview-oss/internal/config"
	"github.com/profoundpanda/postview-oss/jsruntime"
)

// kinds lists artifact kinds in detection priority order.
func kinds(conv artifact.Converter) *artifact.Registry {
	return artifact.NewRegistry(
		artifact.Site{},
		artifact.HTML{},
		artifact.React{ImportMap: importMap(), Head: `<script src="/_pv/runtime/tailwind.js"></script>`},
		artifact.Markdown{},
		artifact.PDF{},
		artifact.Sheet{},
		artifact.Slides{Converter: conv},
		artifact.Image{},
	)
}

func converter(cfg *config.Config) artifact.Converter {
	if cfg.OfficeConverter == "off" {
		return nil
	}
	if lo := office.Find(cfg.OfficeConverter); lo != nil {
		slog.Info("deck previews enabled", "converter", "libreoffice")
		return lo
	}
	slog.Info("deck previews disabled: LibreOffice not found")
	return nil
}

// importMap adds the Postview React bindings to the vendored libraries.
func importMap() map[string]string {
	m := map[string]string{"postview": "/_pv/postview-react.js"}
	for k, v := range jsruntime.Map().Imports {
		m[k] = v
	}
	return m
}

// Package sdk embeds the browser SDK served to every artifact at /_pv/sdk.js.
package sdk

import (
	"embed"
	"io/fs"
)

//go:embed *.js
var files embed.FS

func FS() fs.FS { return files }

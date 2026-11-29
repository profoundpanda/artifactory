package mimetype

import (
	"path"
	"strings"
)

var byExt = map[string]string{
	"html":  "text/html; charset=utf-8",
	"htm":   "text/html; charset=utf-8",
	"css":   "text/css; charset=utf-8",
	"js":    "text/javascript; charset=utf-8",
	"mjs":   "text/javascript; charset=utf-8",
	"cjs":   "text/javascript; charset=utf-8",
	"json":  "application/json",
	"map":   "application/json",
	"txt":   "text/plain; charset=utf-8",
	"md":    "text/markdown; charset=utf-8",
	"csv":   "text/csv; charset=utf-8",
	"xml":   "application/xml",
	"svg":   "image/svg+xml",
	"png":   "image/png",
	"jpg":   "image/jpeg",
	"jpeg":  "image/jpeg",
	"gif":   "image/gif",
	"webp":  "image/webp",
	"avif":  "image/avif",
	"ico":   "image/x-icon",
	"woff":  "font/woff",
	"woff2": "font/woff2",
	"ttf":   "font/ttf",
	"otf":   "font/otf",
	"mp4":   "video/mp4",
	"webm":  "video/webm",
	"mp3":   "audio/mpeg",
	"wav":   "audio/wav",
	"pdf":   "application/pdf",
	"wasm":  "application/wasm",
	"zip":   "application/zip",
	"xlsx":  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"xls":   "application/vnd.ms-excel",
	"pptx":  "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	"docx":  "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
}

func Ext(p string) string { return strings.TrimPrefix(strings.ToLower(path.Ext(p)), ".") }

func ForPath(p string) string {
	if t, ok := byExt[Ext(p)]; ok {
		return t
	}
	return "application/octet-stream"
}

package content

import (
	"io/fs"
	"strings"
)

// Mounts combines file systems under path prefixes, e.g. {"runtime": runtimeFS}.
// Files at the root come from the "" mount.
type Mounts map[string]fs.FS

func (m Mounts) Open(name string) (fs.File, error) {
	if prefix, rest, ok := strings.Cut(name, "/"); ok {
		if sub, found := m[prefix]; found {
			return sub.Open(rest)
		}
	}
	if root, ok := m[""]; ok {
		return root.Open(name)
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

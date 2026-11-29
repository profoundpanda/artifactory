// Package bundler collects local files for publishing: it optionally runs a
// build command and hashes every file in a directory.
package bundler

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type FileEntry struct {
	RelPath string
	AbsPath string
	Hash    string
	Size    int64
}

func RunBuild(command, dir string) error {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Collect hashes a single file, or every file under a directory except hidden
// files and node_modules. Paths are relative to the directory, with forward slashes.
func Collect(root string) ([]FileEntry, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		e, err := entry(root, filepath.Base(root))
		if err != nil {
			return nil, err
		}
		return []FileEntry{e}, nil
	}
	var out []FileEntry
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if path != root && (strings.HasPrefix(name, ".") || name == "node_modules") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		e, err := entry(path, filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		out = append(out, e)
		return nil
	})
	return out, err
}

func entry(path, rel string) (FileEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return FileEntry{}, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return FileEntry{}, err
	}
	return FileEntry{RelPath: rel, AbsPath: path, Hash: hex.EncodeToString(h.Sum(nil)), Size: n}, nil
}

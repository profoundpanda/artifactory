package bundler

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type FileEntry struct {
	RelPath string // path relative to outputDir, with forward slashes
	AbsPath string // absolute path for reading
	Hash    string // sha256 hex
	Size    int64
}

func RunBuild(buildCommand, cwd string) error {
	parts := strings.Fields(buildCommand)
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Dir = cwd
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// HashDirectory walks outputDir, computes sha256 for every file,
// and returns a slice of FileEntry ordered by relative path.
func HashDirectory(outputDir string) ([]FileEntry, error) {
	var entries []FileEntry

	err := filepath.Walk(outputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(outputDir, path)
		if err != nil {
			return err
		}

		hash, err := hashFile(path)
		if err != nil {
			return err
		}

		entries = append(entries, FileEntry{
			RelPath: filepath.ToSlash(rel),
			AbsPath: path,
			Hash:    hash,
			Size:    info.Size(),
		})
		return nil
	})
	return entries, err
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

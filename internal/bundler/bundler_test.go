package bundler

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCollectSkipsHiddenAndNodeModules(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"index.html", "assets/app.js", ".env", "node_modules/x/y.js", ".git/HEAD"} {
		os.MkdirAll(filepath.Join(dir, filepath.Dir(p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), []byte(p), 0o644)
	}
	files, err := Collect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || files[0].RelPath != "assets/app.js" || files[1].RelPath != "index.html" {
		t.Fatalf("got %+v", files)
	}
}

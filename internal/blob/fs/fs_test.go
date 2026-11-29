package fs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/profoundpanda/postview-oss/internal/blob"
)

func hashOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func TestPutOpenDelete(t *testing.T) {
	ctx := context.Background()
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := hashOf("hello")
	if _, err := s.Put(ctx, hashOf("other"), strings.NewReader("hello")); !errors.Is(err, blob.ErrHashMismatch) {
		t.Fatalf("expected mismatch, got %v", err)
	}
	if n, err := s.Put(ctx, h, strings.NewReader("hello")); err != nil || n != 5 {
		t.Fatalf("put: %d %v", n, err)
	}
	r, size, err := s.Open(ctx, h)
	if err != nil || size != 5 {
		t.Fatalf("open: %v", err)
	}
	b, _ := io.ReadAll(r)
	r.Close()
	if string(b) != "hello" {
		t.Fatalf("got %q", b)
	}
	var seen []string
	s.Walk(ctx, func(hash string) error { seen = append(seen, hash); return nil })
	if len(seen) != 1 || seen[0] != h {
		t.Fatalf("walk: %v", seen)
	}
	if err := s.Delete(ctx, h); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.Exists(ctx, h); ok {
		t.Fatal("still exists")
	}
}

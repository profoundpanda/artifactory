//go:build unix

package lock

import "testing"

func TestSecondAcquireFails(t *testing.T) {
	dir := t.TempDir()
	l, err := Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()
	if _, err := Acquire(dir); err == nil {
		t.Fatal("expected second acquire to fail")
	}
}

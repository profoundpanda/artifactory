// Package office converts office documents to PDF with LibreOffice, when it is
// installed. It is optional: without it decks are published as downloads.
package office

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type LibreOffice struct {
	binary string
	slots  chan struct{}
}

// Find returns a converter using the given binary, or the first soffice or
// libreoffice on PATH. It returns nil when none is available.
func Find(binary string) *LibreOffice {
	candidates := []string{binary, "soffice", "libreoffice"}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if p, err := exec.LookPath(c); err == nil {
			return &LibreOffice{binary: p, slots: make(chan struct{}, 1)}
		}
	}
	return nil
}

func (l *LibreOffice) ToPDF(ctx context.Context, filename string, data []byte) ([]byte, error) {
	select {
	case l.slots <- struct{}{}:
		defer func() { <-l.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	dir, err := os.MkdirTemp("", "postview-office-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	in := filepath.Join(dir, "input"+filepath.Ext(filename))
	if err := os.WriteFile(in, data, 0o600); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, l.binary, "--headless", "--norestore", "-env:UserInstallation=file://"+filepath.Join(dir, "profile"), "--convert-to", "pdf", "--outdir", dir, in)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, errors.New(strings.TrimSpace(string(out)) + ": " + err.Error())
	}
	return os.ReadFile(strings.TrimSuffix(in, filepath.Ext(in)) + ".pdf")
}

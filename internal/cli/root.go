// Package cli implements the postview command: server commands (serve, backup,
// restore) and client commands (login, publish, list).
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/profoundpanda/postview-oss/internal/version"
)

func Execute() {
	root := &cobra.Command{
		Use:           "postview",
		Short:         "Self-hosted publishing for AI-made artifacts",
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(serveCmd(), backupCmd(), restoreCmd(), loginCmd(), logoutCmd(), whoamiCmd(), publishCmd(), listCmd())
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

package cli

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/profoundpanda/postview-oss/internal/appdata"
	"github.com/profoundpanda/postview-oss/internal/backup"
	blobfs "github.com/profoundpanda/postview-oss/internal/blob/fs"
	"github.com/profoundpanda/postview-oss/internal/config"
	"github.com/profoundpanda/postview-oss/internal/lock"
	"github.com/profoundpanda/postview-oss/internal/service"
	"github.com/profoundpanda/postview-oss/internal/settings"
	"github.com/profoundpanda/postview-oss/internal/store/sqlite"
	"github.com/profoundpanda/postview-oss/internal/version"
)

const targetHelp = `a directory path, or s3://bucket/prefix (credentials from POSTVIEW_S3_ACCESS_KEY_ID,
POSTVIEW_S3_SECRET_ACCESS_KEY, and optionally POSTVIEW_S3_ENDPOINT, POSTVIEW_S3_REGION, POSTVIEW_S3_PATH_STYLE=true)`

func backupCmd() *cobra.Command {
	var to string
	cmd := &cobra.Command{
		Use:   "backup",
		Short: "Back up a stopped server's data directory (use Admin → Backups while it runs)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.FromEnv()
			if err != nil {
				return err
			}
			l, err := lock.Acquire(cfg.DataDir)
			if err != nil {
				return fmt.Errorf("%w\nWhile the server is running, use Admin → Backups → Back up now instead", err)
			}
			defer l.Release()
			ctx := cmd.Context()
			st, err := sqlite.Open(ctx, filepath.Join(cfg.DataDir, "meta.db"))
			if err != nil {
				return err
			}
			defer st.Close()
			var target backup.Target
			if to != "" {
				target, err = parseTarget(to)
			} else {
				s, serr := settings.NewService(st, settings.Overrides{}).Get(ctx)
				if serr != nil {
					return serr
				}
				target, err = service.TargetFor(s.Backup.Target)
			}
			if err != nil {
				return err
			}
			blobs, err := blobfs.New(filepath.Join(cfg.DataDir, "blobs"))
			if err != nil {
				return err
			}
			engine, err := appdata.NewEngine(filepath.Join(cfg.DataDir, "apps"), func(context.Context) appdata.Limits { return appdata.Limits{} })
			if err != nil {
				return err
			}
			defer engine.Close()
			started := time.Now()
			m, err := backup.Run(ctx, backup.Sources{Meta: st, Apps: engine, Blobs: blobs, TempDir: os.TempDir(), Version: version.Version}, target, 0)
			if err != nil {
				return err
			}
			fmt.Printf("Snapshot %s: %d app databases, %d files (%d new) in %s\n", m.ID, len(m.Apps), m.Blobs, m.NewBlobs, time.Since(started).Round(time.Millisecond))
			return nil
		},
	}
	cmd.Flags().StringVar(&to, "to", "", "backup target: "+targetHelp+"; defaults to the target configured in Admin → Backups")
	return cmd
}

func restoreCmd() *cobra.Command {
	var from, snapshot string
	cmd := &cobra.Command{
		Use:   "restore",
		Short: "Restore a backup into an empty data directory (POSTVIEW_DATA_DIR)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if from == "" {
				return errors.New("--from is required")
			}
			cfg, err := config.FromEnv()
			if err != nil {
				return err
			}
			if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
				return err
			}
			l, err := lock.Acquire(cfg.DataDir)
			if err != nil {
				return err
			}
			defer l.Release()
			target, err := parseTarget(from)
			if err != nil {
				return err
			}
			blobs, err := blobfs.New(filepath.Join(cfg.DataDir, "blobs"))
			if err != nil {
				return err
			}
			m, err := backup.Restore(cmd.Context(), target, snapshot, cfg.DataDir, blobs)
			if err != nil {
				return err
			}
			fmt.Printf("Restored snapshot %s (%d app databases) into %s. Start the server to continue.\n", m.ID, len(m.Apps), cfg.DataDir)
			return nil
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "backup target: "+targetHelp)
	cmd.Flags().StringVar(&snapshot, "snapshot", "", "snapshot ID (default: the latest)")
	return cmd
}

func parseTarget(spec string) (backup.Target, error) {
	if !strings.HasPrefix(spec, "s3://") {
		return backup.NewDir(spec)
	}
	u, err := url.Parse(spec)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid S3 target %q; use s3://bucket/prefix", spec)
	}
	t := &backup.S3{
		Bucket:    u.Host,
		Prefix:    strings.Trim(u.Path, "/"),
		Endpoint:  os.Getenv("POSTVIEW_S3_ENDPOINT"),
		Region:    os.Getenv("POSTVIEW_S3_REGION"),
		AccessKey: os.Getenv("POSTVIEW_S3_ACCESS_KEY_ID"),
		SecretKey: os.Getenv("POSTVIEW_S3_SECRET_ACCESS_KEY"),
		PathStyle: os.Getenv("POSTVIEW_S3_PATH_STYLE") == "true",
	}
	if t.AccessKey == "" || t.SecretKey == "" {
		return nil, errors.New("set POSTVIEW_S3_ACCESS_KEY_ID and POSTVIEW_S3_SECRET_ACCESS_KEY")
	}
	return t, nil
}

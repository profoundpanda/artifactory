package backup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/profoundpanda/postview-oss/internal/appdata"
	blobfs "github.com/profoundpanda/postview-oss/internal/blob/fs"
	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/store/sqlite"
)

func TestBackupAndRestore(t *testing.T) {
	ctx := context.Background()
	data := t.TempDir()
	st, err := sqlite.Open(ctx, filepath.Join(data, "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	st.CreateUser(ctx, &domain.User{ID: "u1", Email: "a@b.c", Role: domain.RoleAdmin, CreatedAt: time.Now()})
	blobs, _ := blobfs.New(filepath.Join(data, "blobs"))
	sum := sha256.Sum256([]byte("<h1>hi</h1>"))
	hash := hex.EncodeToString(sum[:])
	blobs.Put(ctx, hash, strings.NewReader("<h1>hi</h1>"))
	engine, _ := appdata.NewEngine(filepath.Join(data, "apps"), func(context.Context) appdata.Limits { return appdata.Limits{} })
	defer engine.Close()
	const app = "01a22800-0000-7000-8000-00000000abcd"
	cfg, _ := appdata.ParseConfig(nil)
	payload, _ := json.Marshal(map[string]string{"title": "Draft"})
	engine.Apply(ctx, app, cfg, appdata.Caller{UserID: "u1"}, []appdata.Op{{Collection: "tasks", Op: "add", Data: payload}})

	target, _ := NewDir(t.TempDir())
	src := Sources{Meta: st, Apps: engine, Blobs: blobs, TempDir: t.TempDir(), Version: "test"}
	m, err := Run(ctx, src, target, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Apps) != 1 || m.Blobs != 1 || m.NewBlobs != 1 {
		t.Fatalf("manifest: %+v", m)
	}
	time.Sleep(1100 * time.Millisecond)
	if m2, err := Run(ctx, src, target, 1); err != nil || m2.NewBlobs != 0 {
		t.Fatalf("second run should be incremental: %+v %v", m2, err)
	}
	if ids, _ := Snapshots(ctx, target); len(ids) != 1 {
		t.Fatalf("retention should keep one snapshot, got %v", ids)
	}

	restored := t.TempDir()
	rblobs, _ := blobfs.New(filepath.Join(restored, "blobs"))
	if _, err := Restore(ctx, target, "", restored, rblobs); err != nil {
		t.Fatal(err)
	}
	rst, err := sqlite.Open(ctx, filepath.Join(restored, "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer rst.Close()
	if u, err := rst.GetUser(ctx, "u1"); err != nil || u.Email != "a@b.c" {
		t.Fatalf("restored metadata: %v", err)
	}
	if ok, _ := rblobs.Exists(ctx, hash); !ok {
		t.Fatal("restored blob missing")
	}
	rengine, _ := appdata.NewEngine(filepath.Join(restored, "apps"), func(context.Context) appdata.Limits { return appdata.Limits{} })
	defer rengine.Close()
	_, snap, err := rengine.Snapshot(ctx, app, cfg, appdata.Caller{UserID: "u1"}, []string{"tasks"})
	if err != nil || len(snap["tasks"]) != 1 {
		t.Fatalf("restored app data: %v %v", snap, err)
	}
}

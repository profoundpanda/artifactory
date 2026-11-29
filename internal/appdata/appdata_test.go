package appdata

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/profoundpanda/postview-oss/internal/domain"
)

const artifact = "01a22800-0000-7000-8000-000000000001"

func engine(t *testing.T) *Engine {
	t.Helper()
	e, err := NewEngine(t.TempDir(), func(context.Context) Limits {
		return Limits{MaxBytes: 10 << 20, DocsPerCollection: 3, DocBytes: 1024, ChangeRetention: time.Hour, ChangesKept: 100}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.Close() })
	return e
}

func data(v any) json.RawMessage { b, _ := json.Marshal(v); return b }

var (
	alice = Caller{UserID: "alice"}
	bob   = Caller{UserID: "bob"}
	anon  = Caller{}
	edit  = Caller{UserID: "carol", CanWrite: true}
)

func TestDefaultRules(t *testing.T) {
	ctx := context.Background()
	e := engine(t)
	cfg, _ := ParseConfig(nil)

	res, err := e.Apply(ctx, artifact, cfg, alice, []Op{{ClientOpID: "1", Collection: "tasks", Op: "add", ID: "t1", Data: data(map[string]any{"title": "Draft", "meta": map[string]any{"a": 1}})}})
	if err != nil || !res[0].OK || res[0].Doc["_owner"] != "alice" {
		t.Fatalf("add: %+v %v", res, err)
	}
	res, _ = e.Apply(ctx, artifact, cfg, bob, []Op{{Collection: "tasks", Op: "update", ID: "t1", Data: data(map[string]any{"title": "x"})}})
	if res[0].OK {
		t.Fatal("bob must not edit alice's task by default")
	}
	res, _ = e.Apply(ctx, artifact, cfg, edit, []Op{{Collection: "tasks", Op: "update", ID: "t1", Data: data(map[string]any{"done": true, "meta": map[string]any{"b": 2}})}})
	if !res[0].OK || res[0].Doc["done"] != true || res[0].Doc["title"] != "Draft" || res[0].Doc["_version"] != 2 {
		t.Fatalf("editor update should merge: %+v", res[0])
	}
	if meta := res[0].Doc["meta"].(map[string]any); meta["a"] == nil || meta["b"] == nil {
		t.Fatalf("nested objects should merge: %v", meta)
	}
	if _, err := e.Apply(ctx, artifact, cfg, anon, []Op{{Collection: "tasks", Op: "add", Data: data(map[string]any{"x": 1})}}); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatal("anonymous visitors must never write")
	}
	cursor, snap, err := e.Snapshot(ctx, artifact, cfg, anon, []string{"tasks"})
	if err != nil || len(snap["tasks"]) != 1 || cursor != 2 {
		t.Fatalf("anonymous viewers can read by default: %v %v %d", snap, err, cursor)
	}
	res, _ = e.Apply(ctx, artifact, cfg, alice, []Op{{Collection: "tasks", Op: "add", Data: data(map[string]any{"_owner": "x"})}})
	if res[0].OK {
		t.Fatal("reserved fields must be rejected")
	}
}

func TestConfiguredRulesAndLimits(t *testing.T) {
	ctx := context.Background()
	e := engine(t)
	cfg, err := ParseConfig(json.RawMessage(`{"collections":{"notes":{"read":"own","update":"member"},"settings":{"create":"editor"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	e.Apply(ctx, artifact, cfg, alice, []Op{{Collection: "notes", Op: "add", ID: "n1", Data: data(map[string]any{"t": "a"})}})
	e.Apply(ctx, artifact, cfg, bob, []Op{{Collection: "notes", Op: "add", ID: "n2", Data: data(map[string]any{"t": "b"})}})
	_, snap, _ := e.Snapshot(ctx, artifact, cfg, bob, []string{"notes"})
	if len(snap["notes"]) != 1 || snap["notes"][0]["_id"] != "n2" {
		t.Fatalf("own-read should only show bob's note: %v", snap)
	}
	res, _ := e.Apply(ctx, artifact, cfg, bob, []Op{{Collection: "settings", Op: "add", Data: data(map[string]any{"x": 1})}})
	if res[0].OK {
		t.Fatal("only editors may create settings")
	}
	for i := 0; i < 2; i++ {
		e.Apply(ctx, artifact, cfg, alice, []Op{{Collection: "notes", Op: "add", Data: data(map[string]any{"i": i})}})
	}
	res, _ = e.Apply(ctx, artifact, cfg, alice, []Op{{Collection: "notes", Op: "add", Data: data(map[string]any{"over": true})}})
	if res[0].OK {
		t.Fatal("collection document limit should apply")
	}
	if _, err := ParseConfig(json.RawMessage(`{"collections":{"x":{"read":"everyone"}}}`)); err == nil {
		t.Fatal("unknown levels must be rejected")
	}
}

func TestChangesAndKV(t *testing.T) {
	ctx := context.Background()
	e := engine(t)
	cfg, _ := ParseConfig(nil)
	updates, stop := e.Hub().Subscribe(artifact)
	defer stop()
	e.Apply(ctx, artifact, cfg, alice, []Op{{Collection: "tasks", Op: "add", ID: "a", Data: data(map[string]any{"n": 1})}})
	select {
	case <-updates:
	case <-time.After(time.Second):
		t.Fatal("subscribers should be notified")
	}
	e.Apply(ctx, artifact, cfg, alice, []Op{{Collection: "tasks", Op: "remove", ID: "a"}})
	batch, err := e.Changes(ctx, artifact, cfg, bob, 0, 100)
	if err != nil || batch.Reset || batch.More || batch.Next != 2 || len(batch.Events) != 2 || batch.Events[1].Doc != nil {
		t.Fatalf("changes: %+v err=%v", batch, err)
	}

	if _, err := e.KVSet(ctx, artifact, alice, "votes", `{"tacos":1}`, true); err != nil {
		t.Fatal(err)
	}
	e.KVSet(ctx, artifact, alice, "theme", "dark", false)
	if item, _ := e.KVGet(ctx, artifact, bob, "votes", true); item == nil || item.Value != `{"tacos":1}` {
		t.Fatalf("shared value should be visible: %+v", item)
	}
	if item, _ := e.KVGet(ctx, artifact, bob, "theme", false); item != nil {
		t.Fatal("personal values must not leak")
	}
	if keys, _ := e.KVList(ctx, artifact, alice, "", false); len(keys) != 1 || keys[0] != "theme" {
		t.Fatalf("personal list: %v", keys)
	}
	if _, err := e.KVSet(ctx, artifact, anon, "x", "y", true); err == nil {
		t.Fatal("anonymous visitors must not write shared storage")
	}
}

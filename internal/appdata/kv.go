package appdata

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"unicode"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/sqlitex"
)

// Key-value storage compatible with the window.storage API that Claude artifacts
// use. Shared keys are visible to everyone who can view the artifact; personal
// keys belong to one signed-in person.

const kvCollection = "_kv"

type KVItem struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Shared bool   `json:"shared"`
}

func kvID(c Caller, key string, shared bool) (string, error) {
	if key == "" || len(key) > 200 || strings.IndexFunc(key, unicode.IsControl) >= 0 {
		return "", domain.NewError(domain.ErrInvalid, "keys must be 1 to 200 printable characters")
	}
	if shared {
		return "s:" + key, nil
	}
	if !c.Authenticated() {
		return "", domain.NewError(domain.ErrUnauthorized, "sign in to use personal storage")
	}
	return "u:" + c.UserID + ":" + key, nil
}

func (e *Engine) KVGet(ctx context.Context, artifactID string, c Caller, key string, shared bool) (*KVItem, error) {
	id, err := kvID(c, key, shared)
	if err != nil || !e.exists(artifactID) {
		return nil, err
	}
	db, err := e.db(ctx, artifactID)
	if err != nil {
		return nil, err
	}
	r, err := getRow(ctx, db, kvCollection, id)
	if err != nil || r == nil {
		return nil, err
	}
	var v struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal([]byte(r.data), &v); err != nil {
		return nil, err
	}
	return &KVItem{Key: key, Value: v.Value, Shared: shared}, nil
}

func (e *Engine) KVSet(ctx context.Context, artifactID string, c Caller, key, value string, shared bool) (*KVItem, error) {
	if !c.Authenticated() {
		return nil, domain.NewError(domain.ErrUnauthorized, "sign in to save")
	}
	id, err := kvID(c, key, shared)
	if err != nil {
		return nil, err
	}
	limits := e.limits(ctx)
	if limits.DocBytes > 0 && len(value) > limits.DocBytes*4 {
		return nil, domain.NewError(domain.ErrTooLarge, "value is too large")
	}
	if limits.MaxBytes > 0 && e.SizeBytes(artifactID) > limits.MaxBytes {
		return nil, domain.NewError(domain.ErrStorageFull, "this app has reached its data limit")
	}
	data, _ := json.Marshal(map[string]string{"value": value})
	err = e.kvWrite(ctx, artifactID, func(tx *sql.Tx, now string) error {
		_, err := tx.ExecContext(ctx, `insert into docs (collection, id, data, owner, created_at, updated_at, version) values (?, ?, ?, ?, ?, ?, 1)
			on conflict (collection, id) do update set data = excluded.data, updated_at = excluded.updated_at, version = docs.version + 1`,
			kvCollection, id, string(data), c.UserID, now, now)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `insert into changes (collection, doc_id, op, actor, at) values (?, ?, 'set', ?, ?)`, kvCollection, id, c.UserID, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &KVItem{Key: key, Value: value, Shared: shared}, nil
}

func (e *Engine) KVDelete(ctx context.Context, artifactID string, c Caller, key string, shared bool) (bool, error) {
	if !c.Authenticated() {
		return false, domain.NewError(domain.ErrUnauthorized, "sign in to save")
	}
	id, err := kvID(c, key, shared)
	if err != nil || !e.exists(artifactID) {
		return false, err
	}
	deleted := false
	err = e.kvWrite(ctx, artifactID, func(tx *sql.Tx, now string) error {
		res, err := tx.ExecContext(ctx, `delete from docs where collection = ? and id = ?`, kvCollection, id)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		deleted = n > 0
		_, err = tx.ExecContext(ctx, `insert into changes (collection, doc_id, op, actor, at) values (?, ?, 'delete', ?, ?)`, kvCollection, id, c.UserID, now)
		return err
	})
	return deleted, err
}

func (e *Engine) KVList(ctx context.Context, artifactID string, c Caller, prefix string, shared bool) ([]string, error) {
	keys := []string{}
	if !e.exists(artifactID) {
		return keys, nil
	}
	scope := "s:"
	if !shared {
		if !c.Authenticated() {
			return nil, domain.NewError(domain.ErrUnauthorized, "sign in to use personal storage")
		}
		scope = "u:" + c.UserID + ":"
	}
	db, err := e.db(ctx, artifactID)
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, `select id from docs where collection = ? and substr(id, 1, ?) = ? order by id limit 1000`,
		kvCollection, len(scope+prefix), scope+prefix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		keys = append(keys, strings.TrimPrefix(id, scope))
	}
	return keys, rows.Err()
}

func (e *Engine) kvWrite(ctx context.Context, artifactID string, fn func(tx *sql.Tx, now string) error) error {
	db, err := e.db(ctx, artifactID)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx, sqlitex.Now()); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	e.hub.Notify(artifactID)
	return nil
}

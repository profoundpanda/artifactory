package appdata

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/sqlitex"
)

// Doc is a document as clients see it: its fields plus read-only metadata.
type Doc map[string]any

type Op struct {
	ClientOpID string          `json:"clientOpId,omitempty"`
	Collection string          `json:"collection"`
	Op         string          `json:"op"`
	ID         string          `json:"id,omitempty"`
	Data       json.RawMessage `json:"data,omitempty"`
	IfVersion  int             `json:"ifVersion,omitempty"`
}

type Result struct {
	ClientOpID string `json:"clientOpId,omitempty"`
	OK         bool   `json:"ok"`
	Error      string `json:"error,omitempty"`
	Seq        int64  `json:"seq,omitempty"`
	Collection string `json:"collection"`
	ID         string `json:"id"`
	Doc        Doc    `json:"doc"`
}

type row struct {
	id, data, owner, created, updated string
	version                           int
}

func (r row) doc() (Doc, error) {
	d := Doc{}
	if err := json.Unmarshal([]byte(r.data), &d); err != nil {
		return nil, err
	}
	d["_id"], d["_owner"], d["_created"], d["_updated"], d["_version"] = r.id, r.owner, r.created, r.updated, r.version
	return d, nil
}

const docColumns = `id, data, coalesce(owner, ''), created_at, updated_at, version`

func scanRow(s interface{ Scan(...any) error }) (row, error) {
	var r row
	err := s.Scan(&r.id, &r.data, &r.owner, &r.created, &r.updated, &r.version)
	return r, err
}

type querier interface {
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
	ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error)
}

func getRow(ctx context.Context, q querier, collection, id string) (*row, error) {
	r, err := scanRow(q.QueryRowContext(ctx, `select `+docColumns+` from docs where collection = ? and id = ?`, collection, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

// Snapshot returns the current documents of each readable collection and the
// change-log position they reflect.
func (e *Engine) Snapshot(ctx context.Context, artifactID string, cfg *Config, c Caller, collections []string) (int64, map[string][]Doc, error) {
	out := map[string][]Doc{}
	for _, name := range collections {
		if !validCollection(name) {
			return 0, nil, domain.NewError(domain.ErrInvalid, fmt.Sprintf("invalid collection name %q", name))
		}
		if rules := cfg.Rules(name); !c.allows(rules.Read, c.UserID, false) && rules.Read != LevelOwn {
			return 0, nil, domain.NewError(domain.ErrForbidden, fmt.Sprintf("you can't read %q", name))
		}
		out[name] = []Doc{}
	}
	if !e.exists(artifactID) {
		return 0, out, nil
	}
	db, err := e.db(ctx, artifactID)
	if err != nil {
		return 0, nil, err
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback()
	var cursor int64
	if err := tx.QueryRowContext(ctx, `select coalesce(max(seq), 0) from changes`).Scan(&cursor); err != nil {
		return 0, nil, err
	}
	for _, name := range collections {
		rules := cfg.Rules(name)
		rows, err := tx.QueryContext(ctx, `select `+docColumns+` from docs where collection = ? order by created_at, id`, name)
		if err != nil {
			return 0, nil, err
		}
		for rows.Next() {
			r, err := scanRow(rows)
			if err != nil {
				rows.Close()
				return 0, nil, err
			}
			if !c.allows(rules.Read, r.owner, false) {
				continue
			}
			d, err := r.doc()
			if err != nil {
				rows.Close()
				return 0, nil, err
			}
			out[name] = append(out[name], d)
		}
		rows.Close()
	}
	return cursor, out, nil
}

// Apply runs each op in its own transaction so one rejected op doesn't block
// the others, and notifies subscribers once at the end.
func (e *Engine) Apply(ctx context.Context, artifactID string, cfg *Config, c Caller, ops []Op) ([]Result, error) {
	if !c.Authenticated() {
		return nil, domain.NewError(domain.ErrUnauthorized, "sign in to save changes")
	}
	db, err := e.db(ctx, artifactID)
	if err != nil {
		return nil, err
	}
	limits := e.limits(ctx)
	results := make([]Result, len(ops))
	changed := false
	for i, op := range ops {
		res, err := e.apply(ctx, db, artifactID, cfg, c, op, limits)
		if err != nil {
			var de *domain.Error
			if !errors.As(err, &de) {
				return nil, err
			}
			res = Result{ClientOpID: op.ClientOpID, Collection: op.Collection, ID: op.ID, Error: de.Message}
		} else {
			changed = true
		}
		results[i] = res
	}
	if changed {
		e.hub.Notify(artifactID)
		e.maybePrune(ctx, artifactID, db, limits)
	}
	return results, nil
}

func rejected(format string, args ...any) error {
	return domain.NewError(domain.ErrInvalid, fmt.Sprintf(format, args...))
}

func (e *Engine) apply(ctx context.Context, db *sql.DB, artifactID string, cfg *Config, c Caller, op Op, limits Limits) (Result, error) {
	if !validCollection(op.Collection) {
		return Result{}, rejected("invalid collection name %q", op.Collection)
	}
	rules := cfg.Rules(op.Collection)
	if op.Op == "add" && op.ID == "" {
		op.ID = uuid.Must(uuid.NewV7()).String()
	}
	if !docIDPattern.MatchString(op.ID) {
		return Result{}, rejected("invalid document id %q", op.ID)
	}
	var fields map[string]any
	if op.Op != "remove" {
		if err := json.Unmarshal(op.Data, &fields); err != nil || fields == nil {
			return Result{}, rejected("data must be a JSON object")
		}
		for k := range fields {
			if strings.HasPrefix(k, "_") {
				return Result{}, rejected("field names starting with _ are reserved (%q)", k)
			}
		}
	}
	if op.Op != "remove" && limits.MaxBytes > 0 && e.SizeBytes(artifactID) > limits.MaxBytes {
		return Result{}, domain.NewError(domain.ErrStorageFull, "this app has reached its data limit; delete some documents first")
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback()
	existing, err := getRow(ctx, tx, op.Collection, op.ID)
	if err != nil {
		return Result{}, err
	}
	now := sqlitex.Now()
	res := Result{ClientOpID: op.ClientOpID, OK: true, Collection: op.Collection, ID: op.ID}
	var patch []byte

	switch op.Op {
	case "add":
		if !c.allows(rules.Create, "", true) {
			return Result{}, domain.NewError(domain.ErrForbidden, fmt.Sprintf("you can't add to %q", op.Collection))
		}
		if existing != nil {
			return Result{}, domain.NewError(domain.ErrConflict, "a document with this id already exists")
		}
		var count int
		if err := tx.QueryRowContext(ctx, `select count(*) from docs where collection = ?`, op.Collection).Scan(&count); err != nil {
			return Result{}, err
		}
		if limits.DocsPerCollection > 0 && count >= limits.DocsPerCollection {
			return Result{}, rejected("%q is full (%d documents)", op.Collection, limits.DocsPerCollection)
		}
		data, err := encode(fields, limits)
		if err != nil {
			return Result{}, err
		}
		patch = data
		if _, err := tx.ExecContext(ctx, `insert into docs (collection, id, data, owner, created_at, updated_at, version) values (?, ?, ?, ?, ?, ?, 1)`,
			op.Collection, op.ID, string(data), c.UserID, now, now); err != nil {
			return Result{}, err
		}
	case "update", "replace":
		if existing == nil {
			return Result{}, domain.NewError(domain.ErrNotFound, "document not found")
		}
		if !c.allows(rules.Update, existing.owner, true) {
			return Result{}, domain.NewError(domain.ErrForbidden, "you can't edit this document")
		}
		if op.IfVersion > 0 && op.IfVersion != existing.version {
			return Result{}, domain.NewError(domain.ErrConflict, "the document changed since you loaded it")
		}
		merged := fields
		if op.Op == "update" {
			var current map[string]any
			if err := json.Unmarshal([]byte(existing.data), &current); err != nil {
				return Result{}, err
			}
			merged = mergePatch(current, fields)
		}
		data, err := encode(merged, limits)
		if err != nil {
			return Result{}, err
		}
		patch, _ = json.Marshal(fields)
		if _, err := tx.ExecContext(ctx, `update docs set data = ?, updated_at = ?, version = version + 1 where collection = ? and id = ?`,
			string(data), now, op.Collection, op.ID); err != nil {
			return Result{}, err
		}
	case "remove":
		if existing == nil {
			return Result{}, domain.NewError(domain.ErrNotFound, "document not found")
		}
		if !c.allows(rules.Delete, existing.owner, true) {
			return Result{}, domain.NewError(domain.ErrForbidden, "you can't delete this document")
		}
		if _, err := tx.ExecContext(ctx, `delete from docs where collection = ? and id = ?`, op.Collection, op.ID); err != nil {
			return Result{}, err
		}
	default:
		return Result{}, rejected("unknown op %q (use add, update, replace or remove)", op.Op)
	}

	r, err := tx.ExecContext(ctx, `insert into changes (collection, doc_id, op, patch, actor, client_op_id, at) values (?, ?, ?, ?, ?, ?, ?)`,
		op.Collection, op.ID, op.Op, nullableBytes(patch), c.UserID, op.ClientOpID, now)
	if err != nil {
		return Result{}, err
	}
	res.Seq, _ = r.LastInsertId()
	if op.Op != "remove" {
		current, err := getRow(ctx, tx, op.Collection, op.ID)
		if err != nil {
			return Result{}, err
		}
		if res.Doc, err = current.doc(); err != nil {
			return Result{}, err
		}
	}
	return res, tx.Commit()
}

func encode(fields map[string]any, limits Limits) ([]byte, error) {
	data, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	if limits.DocBytes > 0 && len(data) > limits.DocBytes {
		return nil, rejected("documents are limited to %d KB", limits.DocBytes>>10)
	}
	return data, nil
}

func nullableBytes(b []byte) any {
	if b == nil {
		return nil
	}
	return string(b)
}

// mergePatch applies an RFC 7386 JSON merge patch: objects merge recursively
// and null removes a field.
func mergePatch(target, patch map[string]any) map[string]any {
	if target == nil {
		target = map[string]any{}
	}
	for k, v := range patch {
		if v == nil {
			delete(target, k)
			continue
		}
		if pv, ok := v.(map[string]any); ok {
			tv, _ := target[k].(map[string]any)
			target[k] = mergePatch(tv, pv)
			continue
		}
		target[k] = v
	}
	return target
}

type Event struct {
	Seq        int64  `json:"seq"`
	Collection string `json:"collection"`
	ID         string `json:"id"`
	Doc        Doc    `json:"doc"`
}

type ChangeBatch struct {
	Events []Event
	// Next is the cursor to resume from.
	Next int64
	// Reset means the cursor is older than the retained log; reload a snapshot.
	Reset bool
	// More means the batch hit the limit and more changes are waiting.
	More bool
}

// Changes returns readable changes after cursor, each with the document's
// current state (nil once deleted).
func (e *Engine) Changes(ctx context.Context, artifactID string, cfg *Config, c Caller, cursor int64, limit int) (ChangeBatch, error) {
	events, next, reset, more, err := e.changes(ctx, artifactID, cfg, c, cursor, limit)
	return ChangeBatch{Events: events, Next: next, Reset: reset, More: more}, err
}

func (e *Engine) changes(ctx context.Context, artifactID string, cfg *Config, c Caller, cursor int64, limit int) (events []Event, next int64, reset, more bool, err error) {
	next = cursor
	if !e.exists(artifactID) {
		return nil, next, false, false, nil
	}
	db, err := e.db(ctx, artifactID)
	if err != nil {
		return nil, next, false, false, err
	}
	var minSeq sql.NullInt64
	if err := db.QueryRowContext(ctx, `select min(seq) from changes`).Scan(&minSeq); err != nil {
		return nil, next, false, false, err
	}
	if cursor > 0 && minSeq.Valid && cursor < minSeq.Int64-1 {
		return nil, next, true, false, nil
	}
	rows, err := db.QueryContext(ctx, `select seq, collection, doc_id from changes where seq > ? order by seq limit ?`, cursor, limit)
	if err != nil {
		return nil, next, false, false, err
	}
	type change struct {
		seq            int64
		collection, id string
	}
	var changes []change
	for rows.Next() {
		var ch change
		if err := rows.Scan(&ch.seq, &ch.collection, &ch.id); err != nil {
			rows.Close()
			return nil, next, false, false, err
		}
		changes = append(changes, ch)
	}
	rows.Close()
	for _, ch := range changes {
		next = ch.seq
		if strings.HasPrefix(ch.collection, "_") {
			continue
		}
		rules := cfg.Rules(ch.collection)
		r, err := getRow(ctx, db, ch.collection, ch.id)
		if err != nil {
			return nil, next, false, false, err
		}
		ev := Event{Seq: ch.seq, Collection: ch.collection, ID: ch.id}
		if r != nil {
			if !c.allows(rules.Read, r.owner, false) {
				continue
			}
			if ev.Doc, err = r.doc(); err != nil {
				return nil, next, false, false, err
			}
		} else if !c.allows(rules.Read, "", false) && rules.Read != LevelOwn {
			continue
		}
		events = append(events, ev)
	}
	return events, next, false, len(changes) == limit, nil
}

type Change struct {
	Seq   int64           `json:"seq"`
	Op    string          `json:"op"`
	Patch json.RawMessage `json:"patch,omitempty"`
	By    string          `json:"by"`
	At    string          `json:"at"`
}

func (e *Engine) History(ctx context.Context, artifactID string, cfg *Config, c Caller, collection, id string) ([]Change, error) {
	out := []Change{}
	if !e.exists(artifactID) {
		return out, nil
	}
	db, err := e.db(ctx, artifactID)
	if err != nil {
		return nil, err
	}
	r, err := getRow(ctx, db, collection, id)
	if err != nil {
		return nil, err
	}
	owner := ""
	if r != nil {
		owner = r.owner
	}
	if !c.allows(cfg.Rules(collection).Read, owner, false) {
		return nil, domain.ErrForbidden
	}
	rows, err := db.QueryContext(ctx, `select seq, op, patch, coalesce(actor, ''), at from changes where collection = ? and doc_id = ? order by seq`, collection, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ch Change
		var patch sql.NullString
		if err := rows.Scan(&ch.Seq, &ch.Op, &patch, &ch.By, &ch.At); err != nil {
			return nil, err
		}
		if patch.Valid {
			ch.Patch = json.RawMessage(patch.String)
		}
		out = append(out, ch)
	}
	return out, rows.Err()
}

func (e *Engine) maybePrune(ctx context.Context, artifactID string, db *sql.DB, limits Limits) {
	e.mu.Lock()
	h := e.open[artifactID]
	prune := h != nil && h.writes%200 == 0
	if h != nil {
		h.writes++
	}
	e.mu.Unlock()
	if !prune || limits.ChangesKept <= 0 {
		return
	}
	cutoff := sqlitex.FormatTime(time.Now().Add(-limits.ChangeRetention))
	db.ExecContext(ctx, `delete from changes where at < ? and seq <= (select max(seq) from changes) - ?`, cutoff, limits.ChangesKept)
}

type CollectionStat struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Dump returns raw data for owners debugging an app: collection counts, or the
// newest documents of one collection.
func (e *Engine) Dump(ctx context.Context, artifactID, collection string, limit int) (any, error) {
	if !e.exists(artifactID) {
		return []CollectionStat{}, nil
	}
	db, err := e.db(ctx, artifactID)
	if err != nil {
		return nil, err
	}
	if collection == "" {
		rows, err := db.QueryContext(ctx, `select collection, count(*) from docs group by collection order by collection`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		stats := []CollectionStat{}
		for rows.Next() {
			var s CollectionStat
			if err := rows.Scan(&s.Name, &s.Count); err != nil {
				return nil, err
			}
			stats = append(stats, s)
		}
		return stats, rows.Err()
	}
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	rows, err := db.QueryContext(ctx, `select `+docColumns+` from docs where collection = ? order by updated_at desc limit ?`, collection, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	docs := []Doc{}
	for rows.Next() {
		r, err := scanRow(rows)
		if err != nil {
			return nil, err
		}
		d, err := r.doc()
		if err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}

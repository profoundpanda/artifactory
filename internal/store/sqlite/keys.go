package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/profoundpanda/postview-oss/internal/domain"
	"github.com/profoundpanda/postview-oss/internal/sqlitex"
	"github.com/profoundpanda/postview-oss/internal/store"
)

func (s *Store) CreateAPIKey(ctx context.Context, k *store.APIKeyRecord) error {
	_, err := s.q.ExecContext(ctx, `insert into api_keys (id, user_id, label, prefix, key_hash, created_at, expires_at) values (?, ?, ?, ?, ?, ?, ?)`,
		k.ID, k.UserID, k.Label, k.Prefix, k.Hash, sqlitex.FormatTime(k.CreatedAt), sqlitex.FormatTimePtr(k.ExpiresAt))
	return err
}

const apiKeyColumns = `id, user_id, label, prefix, key_hash, created_at, last_used_at, expires_at`

func scanAPIKey(r scanner) (*store.APIKeyRecord, error) {
	var k store.APIKeyRecord
	var created string
	var used, expires sql.NullString
	if err := r.Scan(&k.ID, &k.UserID, &k.Label, &k.Prefix, &k.Hash, &created, &used, &expires); err != nil {
		return nil, notFound(err)
	}
	k.CreatedAt, k.LastUsedAt, k.ExpiresAt = sqlitex.ParseTime(created), sqlitex.ParseTimePtr(used), sqlitex.ParseTimePtr(expires)
	return &k, nil
}

func (s *Store) GetAPIKeyByHash(ctx context.Context, hash string) (*store.APIKeyRecord, error) {
	return scanAPIKey(s.q.QueryRowContext(ctx, `select `+apiKeyColumns+` from api_keys where key_hash = ?`, hash))
}

func (s *Store) ListAPIKeys(ctx context.Context, userID string) ([]domain.APIKey, error) {
	q, args := `select `+apiKeyColumns+` from api_keys`, []any{}
	if userID != "" {
		q, args = q+` where user_id = ?`, append(args, userID)
	}
	rows, err := s.q.QueryContext(ctx, q+` order by created_at desc`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.APIKey
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k.APIKey)
	}
	return out, rows.Err()
}

func (s *Store) DeleteAPIKey(ctx context.Context, id string) error {
	_, err := s.q.ExecContext(ctx, `delete from api_keys where id = ?`, id)
	return err
}

func (s *Store) TouchAPIKey(ctx context.Context, id string, at time.Time) error {
	_, err := s.q.ExecContext(ctx, `update api_keys set last_used_at = ? where id = ?`, sqlitex.FormatTime(at), id)
	return err
}

func (s *Store) CreateOAuthClient(ctx context.Context, c *store.OAuthClient) error {
	uris, err := json.Marshal(c.RedirectURIs)
	if err != nil {
		return err
	}
	_, err = s.q.ExecContext(ctx, `insert into oauth_clients (id, secret_hash, name, redirect_uris, created_at) values (?, ?, ?, ?, ?)`,
		c.ID, c.SecretHash, c.Name, string(uris), sqlitex.FormatTime(c.CreatedAt))
	return err
}

func scanOAuthClient(r scanner) (*store.OAuthClient, error) {
	var c store.OAuthClient
	var uris, created string
	if err := r.Scan(&c.ID, &c.SecretHash, &c.Name, &uris, &created); err != nil {
		return nil, notFound(err)
	}
	c.CreatedAt = sqlitex.ParseTime(created)
	return &c, json.Unmarshal([]byte(uris), &c.RedirectURIs)
}

func (s *Store) GetOAuthClient(ctx context.Context, id string) (*store.OAuthClient, error) {
	return scanOAuthClient(s.q.QueryRowContext(ctx, `select id, secret_hash, name, redirect_uris, created_at from oauth_clients where id = ?`, id))
}

func (s *Store) ListOAuthClients(ctx context.Context) ([]store.OAuthClient, error) {
	rows, err := s.q.QueryContext(ctx, `select id, secret_hash, name, redirect_uris, created_at from oauth_clients order by created_at desc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.OAuthClient
	for rows.Next() {
		c, err := scanOAuthClient(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (s *Store) DeleteOAuthClient(ctx context.Context, id string) error {
	_, err := s.q.ExecContext(ctx, `delete from oauth_clients where id = ?`, id)
	return err
}

func (s *Store) CreateOAuthCode(ctx context.Context, c *store.OAuthCode) error {
	_, err := s.q.ExecContext(ctx, `insert into oauth_codes (code_hash, client_id, user_id, redirect_uri, code_challenge, resource, scope, expires_at)
		values (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.CodeHash, c.ClientID, c.UserID, c.RedirectURI, c.CodeChallenge, c.Resource, c.Scope, sqlitex.FormatTime(c.ExpiresAt))
	return err
}

// TakeOAuthCode returns the code and deletes it, so each code redeems at most once.
func (s *Store) TakeOAuthCode(ctx context.Context, codeHash string) (*store.OAuthCode, error) {
	var c store.OAuthCode
	var expires string
	err := s.q.QueryRowContext(ctx, `delete from oauth_codes where code_hash = ?
		returning code_hash, client_id, user_id, redirect_uri, code_challenge, resource, scope, expires_at`, codeHash).
		Scan(&c.CodeHash, &c.ClientID, &c.UserID, &c.RedirectURI, &c.CodeChallenge, &c.Resource, &c.Scope, &expires)
	if err != nil {
		return nil, notFound(err)
	}
	c.ExpiresAt = sqlitex.ParseTime(expires)
	return &c, nil
}

func (s *Store) CreateOAuthToken(ctx context.Context, t *store.OAuthToken) error {
	_, err := s.q.ExecContext(ctx, `insert into oauth_tokens (token_hash, kind, client_id, user_id, scope, resource, created_at, expires_at)
		values (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.TokenHash, t.Kind, t.ClientID, t.UserID, t.Scope, t.Resource, sqlitex.FormatTime(t.CreatedAt), sqlitex.FormatTime(t.ExpiresAt))
	return err
}

func (s *Store) GetOAuthToken(ctx context.Context, tokenHash string) (*store.OAuthToken, error) {
	var t store.OAuthToken
	var created, expires string
	err := s.q.QueryRowContext(ctx, `select token_hash, kind, client_id, user_id, scope, resource, created_at, expires_at
		from oauth_tokens where token_hash = ?`, tokenHash).
		Scan(&t.TokenHash, &t.Kind, &t.ClientID, &t.UserID, &t.Scope, &t.Resource, &created, &expires)
	if err != nil {
		return nil, notFound(err)
	}
	t.CreatedAt, t.ExpiresAt = sqlitex.ParseTime(created), sqlitex.ParseTime(expires)
	return &t, nil
}

func (s *Store) DeleteOAuthToken(ctx context.Context, tokenHash string) error {
	_, err := s.q.ExecContext(ctx, `delete from oauth_tokens where token_hash = ?`, tokenHash)
	return err
}

func (s *Store) DeleteExpiredOAuth(ctx context.Context, now time.Time) error {
	ts := sqlitex.FormatTime(now)
	if _, err := s.q.ExecContext(ctx, `delete from oauth_tokens where expires_at < ?`, ts); err != nil {
		return err
	}
	_, err := s.q.ExecContext(ctx, `delete from oauth_codes where expires_at < ?`, ts)
	return err
}

func (s *Store) AppendAudit(ctx context.Context, e *domain.AuditEntry) error {
	res, err := s.q.ExecContext(ctx, `insert into audit_log (at, actor_id, actor_email, action, target_type, target_id, detail) values (?, ?, ?, ?, ?, ?, ?)`,
		sqlitex.FormatTime(e.At), nullable(e.ActorID), nullable(e.ActorEmail), e.Action, nullable(e.TargetType), nullable(e.TargetID), rawOrNil(e.Detail))
	if err != nil {
		return err
	}
	e.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) ListAudit(ctx context.Context, f store.AuditFilter) ([]domain.AuditEntry, error) {
	q := `select id, at, coalesce(actor_id, ''), coalesce(actor_email, ''), action, coalesce(target_type, ''), coalesce(target_id, ''), detail from audit_log where 1 = 1`
	var args []any
	if f.ActorID != "" {
		q, args = q+` and actor_id = ?`, append(args, f.ActorID)
	}
	if f.Action != "" {
		q, args = q+` and action = ?`, append(args, f.Action)
	}
	if f.TargetID != "" {
		q, args = q+` and target_id = ?`, append(args, f.TargetID)
	}
	if f.Before > 0 {
		q, args = q+` and id < ?`, append(args, f.Before)
	}
	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.q.QueryContext(ctx, q+` order by id desc limit ?`, append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.AuditEntry
	for rows.Next() {
		var e domain.AuditEntry
		var at string
		var detail sql.NullString
		if err := rows.Scan(&e.ID, &at, &e.ActorID, &e.ActorEmail, &e.Action, &e.TargetType, &e.TargetID, &detail); err != nil {
			return nil, err
		}
		e.At = sqlitex.ParseTime(at)
		if detail.Valid {
			e.Detail = json.RawMessage(detail.String)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

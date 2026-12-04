package sqlite

import (
	"context"

	"github.com/profoundpanda/postview/internal/domain"
	"github.com/profoundpanda/postview/internal/sqlitex"
)

func (s *Store) ListTags(ctx context.Context) ([]domain.Tag, error) {
	rows, err := s.q.QueryContext(ctx, `select t.name, t.created_at,
		(select count(*) from artifact_tags x join artifacts a on a.id = x.artifact_id where x.tag = t.name and a.deleted_at is null)
		from tags t order by t.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Tag{}
	for rows.Next() {
		var t domain.Tag
		var created string
		if err := rows.Scan(&t.Name, &created, &t.Artifacts); err != nil {
			return nil, err
		}
		t.CreatedAt = sqlitex.ParseTime(created)
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) CreateTag(ctx context.Context, t *domain.Tag) error {
	_, err := s.q.ExecContext(ctx, `insert into tags (name, created_at) values (?, ?)`, t.Name, sqlitex.FormatTime(t.CreatedAt))
	return err
}

func (s *Store) RenameTag(ctx context.Context, from, to string) error {
	res, err := s.q.ExecContext(ctx, `update tags set name = ? where name = ?`, to, from)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) DeleteTag(ctx context.Context, name string) error {
	res, err := s.q.ExecContext(ctx, `delete from tags where name = ?`, name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

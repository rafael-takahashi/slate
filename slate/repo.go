package slate

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepo(pool *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{pool: pool}
}

func (r *PostgresRepo) Get(ctx context.Context, path Path) (Slate, error) {
	s := Slate{Path: path}
	err := r.pool.QueryRow(ctx,
		`SELECT content, version, locked FROM slates WHERE path = $1`, path.String(),
	).Scan(&s.Content, &s.Version, &s.Locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return Slate{}, ErrNotFound
	}
	if err != nil {
		return Slate{}, err
	}
	return s, nil
}

func (r *PostgresRepo) Write(ctx context.Context, path Path, content string, baseVersion int) (newVersion int, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	if _, err = tx.Exec(ctx,
		`INSERT INTO slates (path) VALUES ($1) ON CONFLICT (path) DO NOTHING`, path.String(),
	); err != nil {
		return 0, err
	}

	var current Slate
	if err = tx.QueryRow(ctx,
		`SELECT content, version, locked FROM slates WHERE path = $1 FOR UPDATE`, path.String(),
	).Scan(&current.Content, &current.Version, &current.Locked); err != nil {
		return 0, err
	}

	if current.Locked {
		return 0, ErrLocked
	}
	if baseVersion > current.Version {
		return 0, ErrBadBase
	}
	if baseVersion < current.Version {
		return 0, ErrConflict
	}

	newVersion = current.Version + 1
	if _, err = tx.Exec(ctx,
		`UPDATE slates SET content = $1, version = $2, updated_at = NOW() WHERE path = $3`,
		content, newVersion, path.String(),
	); err != nil {
		return 0, err
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, err
	}
	return newVersion, nil
}

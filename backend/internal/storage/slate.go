package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TakedownNotice is the fixed body written by the admin kill switch.
const TakedownNotice = "This page has been removed."

var (
	ErrLocked    = errors.New("slate is locked")
	ErrConflict  = errors.New("version conflict")
	ErrBadBase   = errors.New("base_version ahead of current")
)

type Slate struct {
	Path    string
	Content string
	Version int
	Locked  bool
}

type SlateRepo struct {
	pool *pgxpool.Pool
}

func NewSlateRepo(pool *pgxpool.Pool) *SlateRepo {
	return &SlateRepo{pool: pool}
}

// GetOrCreate returns the slate at path, creating an empty row if missing.
// "First read claims the path" per spec section 2.7.
func (r *SlateRepo) GetOrCreate(ctx context.Context, path string) (Slate, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Slate{}, err
	}
	defer tx.Rollback(ctx)

	var s Slate
	s.Path = path
	err = tx.QueryRow(ctx,
		`SELECT content, version, locked FROM slates WHERE path = $1`, path,
	).Scan(&s.Content, &s.Version, &s.Locked)
	if errors.Is(err, pgx.ErrNoRows) {
		_, err = tx.Exec(ctx,
			`INSERT INTO slates (path) VALUES ($1) ON CONFLICT (path) DO NOTHING`, path)
		if err != nil {
			return Slate{}, err
		}
		// Re-read in case of concurrent creation winning the race.
		err = tx.QueryRow(ctx,
			`SELECT content, version, locked FROM slates WHERE path = $1`, path,
		).Scan(&s.Content, &s.Version, &s.Locked)
	}
	if err != nil {
		return Slate{}, err
	}
	return s, tx.Commit(ctx)
}

// Write applies optimistic-concurrency update against baseVersion.
// Returns the new version on success. Possible errors:
//   - ErrLocked: row marked locked (admin takedown). Caller responds 423.
//   - ErrBadBase: baseVersion > current. Caller responds 400.
//   - ErrConflict: baseVersion < current. Caller responds 409 with current state;
//     use Get to fetch it.
func (r *SlateRepo) Write(ctx context.Context, path, content string, baseVersion int) (newVersion int, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var current Slate
	err = tx.QueryRow(ctx,
		`SELECT content, version, locked FROM slates WHERE path = $1 FOR UPDATE`, path,
	).Scan(&current.Content, &current.Version, &current.Locked)
	if errors.Is(err, pgx.ErrNoRows) {
		_, err = tx.Exec(ctx, `INSERT INTO slates (path) VALUES ($1)`, path)
		if err != nil {
			return 0, err
		}
		current.Version = 0
		current.Locked = false
	} else if err != nil {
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
	_, err = tx.Exec(ctx,
		`UPDATE slates SET content = $1, version = $2, updated_at = NOW() WHERE path = $3`,
		content, newVersion, path,
	)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return newVersion, nil
}

// Takedown sets a fixed notice and locks the row. Idempotent.
func (r *SlateRepo) Takedown(ctx context.Context, path string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx,
		`UPDATE slates SET content = $1, locked = TRUE, version = version + 1, updated_at = NOW() WHERE path = $2`,
		TakedownNotice, path,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		_, err = tx.Exec(ctx,
			`INSERT INTO slates (path, content, version, locked) VALUES ($1, $2, 1, TRUE)`,
			path, TakedownNotice,
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

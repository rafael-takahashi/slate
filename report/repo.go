package report

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepo(pool *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{pool: pool}
}

func (r *PostgresRepo) Insert(ctx context.Context, rep Report) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO reports (path, category, context, reporter_ip) VALUES ($1, $2, $3, $4)`,
		rep.Path.String(), rep.Category.String(), rep.Context, rep.ReporterIP,
	)
	return err
}

// DeleteOlderThan removes reports past the retention window, so reporter IPs
// (PII) are not stored indefinitely. Returns the number of rows deleted.
func (r *PostgresRepo) DeleteOlderThan(ctx context.Context, age time.Duration) (int64, error) {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM reports WHERE created_at < NOW() - make_interval(secs => $1)`,
		age.Seconds(),
	)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

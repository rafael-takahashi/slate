package report

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepo is the Postgres-backed Store.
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

package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Report struct {
	Path       string
	Category   string
	Context    string
	ReporterIP string
}

type ReportRepo struct {
	pool *pgxpool.Pool
}

func NewReportRepo(pool *pgxpool.Pool) *ReportRepo {
	return &ReportRepo{pool: pool}
}

func (r *ReportRepo) Insert(ctx context.Context, rep Report) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO reports (path, category, context, reporter_ip) VALUES ($1, $2, $3, $4)`,
		rep.Path, rep.Category, rep.Context, rep.ReporterIP,
	)
	return err
}

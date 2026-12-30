package postgres

import (
	"context"
	"fmt"

	"data-quality-analyzer-go/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ReportRepository struct {
	pool *pgxpool.Pool
}

func NewReportRepository(pool *pgxpool.Pool) *ReportRepository {
	return &ReportRepository{
		pool: pool,
	}
}

func (r *ReportRepository) Save(
	ctx context.Context,
	report *model.Report,
) error {
	query := `
        INSERT INTO reports (
            filename,
            rows,
            columns,
            missing,
            duplicates,
            outliers
        )
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id, created_at
    `

	err := r.pool.QueryRow(
		ctx,
		query,
		report.Filename,
		report.Rows,
		report.Columns,
		report.Missing,
		report.Duplicates,
		report.Outliers,
	).Scan(
		&report.ID,
		&report.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("save report: %w", err)
	}

	return nil
}

func (r *ReportRepository) GetByID(
	ctx context.Context,
	id string,
) (*model.Report, error) {
	query := `
        SELECT id, filename, rows, columns,
               missing, duplicates, outliers, created_at
        FROM reports
        WHERE id = $1
    `

	var report model.Report

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&report.ID,
		&report.Filename,
		&report.Rows,
		&report.Columns,
		&report.Missing,
		&report.Duplicates,
		&report.Outliers,
		&report.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("get report: %w", err)
	}

	return &report, nil
}

func (r *ReportRepository) List(
	ctx context.Context,
	limit, offset int,
) ([]model.Report, error) {
	query := `
        SELECT id, filename, rows, columns,
               missing, duplicates, outliers, created_at
        FROM reports
        ORDER BY created_at DESC, id DESC
        LIMIT $1 OFFSET $2
    `

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list reports: %w", err)
	}
	defer rows.Close()

	reports := make([]model.Report, 0)

	for rows.Next() {
		var report model.Report

		err := rows.Scan(
			&report.ID,
			&report.Filename,
			&report.Rows,
			&report.Columns,
			&report.Missing,
			&report.Duplicates,
			&report.Outliers,
			&report.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("scan report: %w", err)
		}

		reports = append(reports, report)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate reports: %w", err)
	}

	return reports, nil
}

func (r *ReportRepository) Delete(
	ctx context.Context,
	id string,
) (bool, error) {
	query := `
        DELETE FROM reports
        WHERE id = $1
    `

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return false, fmt.Errorf("delete report: %w", err)
	}

	return result.RowsAffected() > 0, nil
}

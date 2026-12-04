package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Aufadholi/safe-to-spend-api/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("data tidak ditemukan")

type CycleRepository struct {
	db *pgxpool.Pool
}

func NewCycleRepository(db *pgxpool.Pool) *CycleRepository {
	return &CycleRepository{db: db}
}

func (r *CycleRepository) GetAllCategories(ctx context.Context) ([]model.Category, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, color_hex
		FROM categories
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.Category, 0)
	for rows.Next() {
		var cat model.Category
		if err := rows.Scan(&cat.ID, &cat.Name, &cat.ColorHex); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}

	return categories, rows.Err()
}

func (r *CycleRepository) CreateCycle(ctx context.Context, title string, totalBudget int64, startDate, endDate time.Time) (*model.BudgetCycle, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	// Rollback aman dipanggil lewat defer; jika tx.Commit sudah sukses, Rollback tidak melakukan apa-apa
	defer tx.Rollback(ctx)

	// 1. Nonaktifkan siklus yang sedang aktif (jika ada)
	_, err = tx.Exec(ctx, `UPDATE budget_cycles SET is_active = FALSE WHERE is_active = TRUE`)
	if err != nil {
		return nil, err
	}

	// 2. Masukkan siklus baru sebagai siklus aktif
	var cycle model.BudgetCycle
	var startDB, endDB time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO budget_cycles (title, total_budget, start_date, end_date, is_active)
		VALUES ($1, $2, $3, $4, TRUE)
		RETURNING id, title, total_budget, start_date, end_date, is_active, created_at
	`, title, totalBudget, startDate, endDate).Scan(
		&cycle.ID,
		&cycle.Title,
		&cycle.TotalBudget,
		&startDB,
		&endDB,
		&cycle.IsActive,
		&cycle.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	cycle.StartDate = startDB.Format("2006-01-02")
	cycle.EndDate = endDB.Format("2006-01-02")
	return &cycle, nil
}

func (r *CycleRepository) GetActiveCycle(ctx context.Context) (*model.BudgetCycle, error) {
	var cycle model.BudgetCycle
	var startDB, endDB time.Time

	err := r.db.QueryRow(ctx, `
		SELECT id, title, total_budget, start_date, end_date, is_active, created_at
		FROM budget_cycles
		WHERE is_active = TRUE
		LIMIT 1
	`).Scan(
		&cycle.ID,
		&cycle.Title,
		&cycle.TotalBudget,
		&startDB,
		&endDB,
		&cycle.IsActive,
		&cycle.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	cycle.StartDate = startDB.Format("2006-01-02")
	cycle.EndDate = endDB.Format("2006-01-02")
	return &cycle, nil
}

func (r *CycleRepository) UpdateActiveCycle(ctx context.Context, cycleID int64, title string, totalBudget int64, endDate time.Time) (*model.BudgetCycle, error) {
	var cycle model.BudgetCycle
	var startDB, endDB time.Time

	err := r.db.QueryRow(ctx, `
		UPDATE budget_cycles
		SET title = $1, total_budget = $2, end_date = $3
		WHERE id = $4 AND is_active = TRUE
		RETURNING id, title, total_budget, start_date, end_date, is_active, created_at
	`, title, totalBudget, endDate, cycleID).Scan(
		&cycle.ID,
		&cycle.Title,
		&cycle.TotalBudget,
		&startDB,
		&endDB,
		&cycle.IsActive,
		&cycle.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	cycle.StartDate = startDB.Format("2006-01-02")
	cycle.EndDate = endDB.Format("2006-01-02")
	return &cycle, nil
}

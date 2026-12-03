package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Aufadholi/safe-to-spend-api/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInvalidCategory = errors.New("kategori tidak ditemukan")

type FinanceRepository struct {
	db *pgxpool.Pool
}

func NewFinanceRepository(db *pgxpool.Pool) *FinanceRepository {
	return &FinanceRepository{db: db}
}

// --- Fixed Bills ---

func (r *FinanceRepository) CreateFixedBill(ctx context.Context, cycleID int64, name string, amount int64) (*model.FixedBill, error) {
	var bill model.FixedBill
	err := r.db.QueryRow(ctx, `
		INSERT INTO fixed_bills (cycle_id, name, amount)
		VALUES ($1, $2, $3)
		RETURNING id, cycle_id, name, amount, is_paid, created_at
	`, cycleID, name, amount).Scan(
		&bill.ID, &bill.CycleID, &bill.Name, &bill.Amount, &bill.IsPaid, &bill.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &bill, nil
}

func (r *FinanceRepository) GetFixedBillsByCycle(ctx context.Context, cycleID int64) ([]model.FixedBill, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, cycle_id, name, amount, is_paid, created_at
		FROM fixed_bills
		WHERE cycle_id = $1
		ORDER BY id ASC
	`, cycleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bills := make([]model.FixedBill, 0)
	for rows.Next() {
		var b model.FixedBill
		if err := rows.Scan(&b.ID, &b.CycleID, &b.Name, &b.Amount, &b.IsPaid, &b.CreatedAt); err != nil {
			return nil, err
		}
		bills = append(bills, b)
	}
	return bills, rows.Err()
}

func (r *FinanceRepository) ToggleFixedBillPaid(ctx context.Context, billID int64) (*model.FixedBill, error) {
	var bill model.FixedBill
	err := r.db.QueryRow(ctx, `
		UPDATE fixed_bills
		SET is_paid = NOT is_paid
		WHERE id = $1
		RETURNING id, cycle_id, name, amount, is_paid, created_at
	`, billID).Scan(
		&bill.ID, &bill.CycleID, &bill.Name, &bill.Amount, &bill.IsPaid, &bill.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &bill, nil
}

func (r *FinanceRepository) DeleteFixedBill(ctx context.Context, billID int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM fixed_bills WHERE id = $1`, billID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Transactions (dengan JOIN categories) ---

func (r *FinanceRepository) CreateTransaction(ctx context.Context, cycleID int64, categoryID int, amount int64, note string, transactedAt time.Time) (*model.Transaction, error) {
	var t model.Transaction
	// Menggunakan CTE agar sekali query langsung INSERT sekaligus JOIN nama & warna kategori
	err := r.db.QueryRow(ctx, `
		WITH inserted AS (
			INSERT INTO transactions (cycle_id, category_id, amount, note, transacted_at)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, cycle_id, category_id, amount, note, transacted_at, created_at
		)
		SELECT i.id, i.cycle_id, i.category_id, c.name, c.color_hex, i.amount, i.note, i.transacted_at, i.created_at
		FROM inserted i
		INNER JOIN categories c ON c.id = i.category_id
	`, cycleID, categoryID, amount, note, transactedAt).Scan(
		&t.ID, &t.CycleID, &t.CategoryID, &t.CategoryName, &t.CategoryColor,
		&t.Amount, &t.Note, &t.TransactedAt, &t.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, ErrInvalidCategory
		}
		return nil, err
	}
	return &t, nil
}

func (r *FinanceRepository) GetTransactionsByCycle(ctx context.Context, cycleID int64) ([]model.Transaction, error) {
	rows, err := r.db.Query(ctx, `
		SELECT t.id, t.cycle_id, t.category_id, c.name, c.color_hex, t.amount, t.note, t.transacted_at, t.created_at
		FROM transactions t
		INNER JOIN categories c ON c.id = t.category_id
		WHERE t.cycle_id = $1
		ORDER BY t.transacted_at DESC, t.id DESC
	`, cycleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	txs := make([]model.Transaction, 0)
	for rows.Next() {
		var t model.Transaction
		if err := rows.Scan(
			&t.ID, &t.CycleID, &t.CategoryID, &t.CategoryName, &t.CategoryColor,
			&t.Amount, &t.Note, &t.TransactedAt, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		txs = append(txs, t)
	}
	return txs, rows.Err()
}

func (r *FinanceRepository) DeleteTransaction(ctx context.Context, txID int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM transactions WHERE id = $1`, txID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Agregasi untuk Rumus Safe-to-Spend ---

func (r *FinanceRepository) GetTotalFixedBills(ctx context.Context, cycleID int64) (int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM fixed_bills
		WHERE cycle_id = $1
	`, cycleID).Scan(&total)
	return total, err
}

func (r *FinanceRepository) GetSpendingTotals(ctx context.Context, cycleID int64, startOfToday time.Time) (totalSpent, spentToday, spentBeforeToday int64, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(amount), 0) AS total_spent,
			COALESCE(SUM(amount) FILTER (WHERE transacted_at >= $2), 0) AS spent_today,
			COALESCE(SUM(amount) FILTER (WHERE transacted_at < $2), 0) AS spent_before_today
		FROM transactions
		WHERE cycle_id = $1
	`, cycleID, startOfToday).Scan(&totalSpent, &spentToday, &spentBeforeToday)
	return
}

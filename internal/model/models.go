package model

import "time"

// --- Entities (Data dari Database) ---

type Category struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	ColorHex string `json:"color_hex"`
}

type BudgetCycle struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	TotalBudget int64     `json:"total_budget"`
	StartDate   string    `json:"start_date"` // Format: YYYY-MM-DD
	EndDate     string    `json:"end_date"`   // Format: YYYY-MM-DD
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

type FixedBill struct {
	ID        int64     `json:"id"`
	CycleID   int64     `json:"cycle_id"`
	Name      string    `json:"name"`
	Amount    int64     `json:"amount"`
	IsPaid    bool      `json:"is_paid"`
	CreatedAt time.Time `json:"created_at"`
}

type Transaction struct {
	ID            int64     `json:"id"`
	CycleID       int64     `json:"cycle_id"`
	CategoryID    int       `json:"category_id"`
	CategoryName  string    `json:"category_name,omitempty"`
	CategoryColor string    `json:"category_color,omitempty"`
	Amount        int64     `json:"amount"`
	Note          string    `json:"note"`
	TransactedAt  time.Time `json:"transacted_at"`
	CreatedAt     time.Time `json:"created_at"`
}

// --- Request DTOs (Input JSON dari Client) ---

type CreateCycleRequest struct {
	Title        string `json:"title" binding:"required,max=100"`
	TotalBudget  int64  `json:"total_budget" binding:"required,gt=0"`
	StartDate    string `json:"start_date"`    // Opsional; jika kosong otomatis hari ini (WIB)
	EndDate      string `json:"end_date"`      // Opsional jika duration_days diisi
	DurationDays int    `json:"duration_days"` // Contoh: 7, 14, 30
}

type UpdateCycleRequest struct {
	Title        *string `json:"title"`
	TotalBudget  *int64  `json:"total_budget"`
	DurationDays *int    `json:"duration_days"`
}

type CreateFixedBillRequest struct {
	Name   string `json:"name" binding:"required,max=100"`
	Amount int64  `json:"amount" binding:"required,gt=0"`
}

type CreateTransactionRequest struct {
	CategoryID   int        `json:"category_id" binding:"required,gt=0"`
	Amount       int64      `json:"amount" binding:"required,gt=0"`
	Note         string     `json:"note" binding:"max=255"`
	TransactedAt *time.Time `json:"transacted_at"` // Opsional; jika kosong otomatis diisi waktu sekarang
}

type DailySummaryResponse struct {
	CycleID          int64  `json:"cycle_id"`
	CycleTitle       string `json:"cycle_title"`
	StartDate        string `json:"start_date"`
	EndDate          string `json:"end_date"`
	TotalBudget      int64  `json:"total_budget"`
	TotalFixedBills  int64  `json:"total_fixed_bills"`
	NetCycleBudget   int64  `json:"net_cycle_budget"`    // TotalBudget - TotalFixedBills
	TotalSpentCycle  int64  `json:"total_spent_cycle"`   // Total transaksi di siklus ini
	RemainingBudget  int64  `json:"remaining_budget"`    // Sisa dana bersih sampai akhir siklus
	RemainingDays    int    `json:"remaining_days"`      // Sisa hari (termasuk hari ini)
	DailyLimitToday  int64  `json:"daily_limit_today"`   // Jatah awal hari ini sebelum belanja
	SpentToday       int64  `json:"spent_today"`         // Total belanja hari ini (WIB)
	SafeToSpendToday int64  `json:"safe_to_spend_today"` // Angka besar di beranda aplikasi
	Status           string `json:"status"`              // "safe", "warning", atau "overbudget"
	IsCycleExpired   bool   `json:"is_cycle_expired"`
}

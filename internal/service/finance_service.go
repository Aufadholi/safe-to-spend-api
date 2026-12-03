package service

import (
	"context"
	"time"

	"github.com/Aufadholi/safe-to-spend-api/internal/model"
	"github.com/Aufadholi/safe-to-spend-api/internal/repository"
)

var wibZone = time.FixedZone("WIB", 7*3600)

type FinanceService struct {
	cycleRepo   *repository.CycleRepository
	financeRepo *repository.FinanceRepository
}

func NewFinanceService(cycleRepo *repository.CycleRepository, financeRepo *repository.FinanceRepository) *FinanceService {
	return &FinanceService{
		cycleRepo:   cycleRepo,
		financeRepo: financeRepo,
	}
}

// --- Fixed Bills ---

func (s *FinanceService) AddFixedBill(ctx context.Context, req model.CreateFixedBillRequest) (*model.FixedBill, error) {
	cycle, err := s.cycleRepo.GetActiveCycle(ctx)
	if err != nil {
		return nil, err
	}
	return s.financeRepo.CreateFixedBill(ctx, cycle.ID, req.Name, req.Amount)
}

func (s *FinanceService) GetActiveFixedBills(ctx context.Context) ([]model.FixedBill, error) {
	cycle, err := s.cycleRepo.GetActiveCycle(ctx)
	if err != nil {
		return nil, err
	}
	return s.financeRepo.GetFixedBillsByCycle(ctx, cycle.ID)
}

func (s *FinanceService) ToggleFixedBillPaid(ctx context.Context, billID int64) (*model.FixedBill, error) {
	return s.financeRepo.ToggleFixedBillPaid(ctx, billID)
}

func (s *FinanceService) DeleteFixedBill(ctx context.Context, billID int64) error {
	return s.financeRepo.DeleteFixedBill(ctx, billID)
}

// --- Transactions ---

func (s *FinanceService) AddTransaction(ctx context.Context, req model.CreateTransactionRequest) (*model.Transaction, error) {
	cycle, err := s.cycleRepo.GetActiveCycle(ctx)
	if err != nil {
		return nil, err
	}

	transactedAt := time.Now().In(wibZone)
	if req.TransactedAt != nil {
		transactedAt = req.TransactedAt.In(wibZone)
	}

	return s.financeRepo.CreateTransaction(ctx, cycle.ID, req.CategoryID, req.Amount, req.Note, transactedAt)
}

func (s *FinanceService) GetActiveTransactions(ctx context.Context) ([]model.Transaction, error) {
	cycle, err := s.cycleRepo.GetActiveCycle(ctx)
	if err != nil {
		return nil, err
	}
	return s.financeRepo.GetTransactionsByCycle(ctx, cycle.ID)
}

func (s *FinanceService) DeleteTransaction(ctx context.Context, txID int64) error {
	return s.financeRepo.DeleteTransaction(ctx, txID)
}

// --- Inti Rumus Safe-to-Spend ---

func (s *FinanceService) GetDailySummary(ctx context.Context) (*model.DailySummaryResponse, error) {
	cycle, err := s.cycleRepo.GetActiveCycle(ctx)
	if err != nil {
		return nil, err
	}

	nowWIB := time.Now().In(wibZone)
	startOfTodayWIB := time.Date(nowWIB.Year(), nowWIB.Month(), nowWIB.Day(), 0, 0, 0, 0, wibZone)

	startDate, err := time.ParseInLocation("2006-01-02", cycle.StartDate, wibZone)
	if err != nil {
		return nil, err
	}
	endDate, err := time.ParseInLocation("2006-01-02", cycle.EndDate, wibZone)
	if err != nil {
		return nil, err
	}

	// Hitung sisa hari dalam siklus (minimal 1 agar tidak pernah terjadi pembagian dengan nol)
	var remainingDays int
	isExpired := false

	switch {
	case startOfTodayWIB.Before(startDate):
		remainingDays = int(endDate.Sub(startDate).Hours()/24) + 1
	case startOfTodayWIB.After(endDate):
		remainingDays = 1
		isExpired = true
	default:
		remainingDays = int(endDate.Sub(startOfTodayWIB).Hours()/24) + 1
	}
	if remainingDays < 1 {
		remainingDays = 1
	}

	totalFixedBills, err := s.financeRepo.GetTotalFixedBills(ctx, cycle.ID)
	if err != nil {
		return nil, err
	}

	totalSpent, spentToday, spentBeforeToday, err := s.financeRepo.GetSpendingTotals(ctx, cycle.ID, startOfTodayWIB)
	if err != nil {
		return nil, err
	}

	netCycleBudget := cycle.TotalBudget - totalFixedBills
	remainingBudget := netCycleBudget - totalSpent

	availableStartOfToday := netCycleBudget - spentBeforeToday
	dailyLimitToday := availableStartOfToday / int64(remainingDays)
	safeToSpendToday := dailyLimitToday - spentToday

	// Tentukan indikator warna UI di Kotlin nanti
	status := "safe"
	if safeToSpendToday < 0 {
		status = "overbudget"
	} else if dailyLimitToday > 0 && safeToSpendToday <= (dailyLimitToday*20)/100 {
		status = "warning"
	}

	return &model.DailySummaryResponse{
		CycleID:          cycle.ID,
		CycleTitle:       cycle.Title,
		StartDate:        cycle.StartDate,
		EndDate:          cycle.EndDate,
		TotalBudget:      cycle.TotalBudget,
		TotalFixedBills:  totalFixedBills,
		NetCycleBudget:   netCycleBudget,
		TotalSpentCycle:  totalSpent,
		RemainingBudget:  remainingBudget,
		RemainingDays:    remainingDays,
		DailyLimitToday:  dailyLimitToday,
		SpentToday:       spentToday,
		SafeToSpendToday: safeToSpendToday,
		Status:           status,
		IsCycleExpired:   isExpired,
	}, nil
}

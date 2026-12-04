package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Aufadholi/safe-to-spend-api/internal/model"
	"github.com/Aufadholi/safe-to-spend-api/internal/repository"
)

var (
	ErrInvalidDate  = errors.New("format tanggal harus YYYY-MM-DD dan end_date tidak boleh sebelum start_date")
	ErrInvalidInput = errors.New("input tidak valid: pastikan budget > 0 dan jumlah hari antara 1-365")
)

type CycleService struct {
	repo *repository.CycleRepository
}

func NewCycleService(repo *repository.CycleRepository) *CycleService {
	return &CycleService{repo: repo}
}

func (s *CycleService) GetCategories(ctx context.Context) ([]model.Category, error) {
	return s.repo.GetAllCategories(ctx)
}

func (s *CycleService) CreateCycle(ctx context.Context, req model.CreateCycleRequest) (*model.BudgetCycle, error) {
	nowWIB := time.Now().In(wibZone)
	var startDate, endDate time.Time
	var err error

	// Jika start_date kosong, otomatis mulai hari ini (WIB)
	if strings.TrimSpace(req.StartDate) == "" {
		startDate = time.Date(nowWIB.Year(), nowWIB.Month(), nowWIB.Day(), 0, 0, 0, 0, wibZone)
	} else {
		startDate, err = time.ParseInLocation("2006-01-02", req.StartDate, wibZone)
		if err != nil {
			return nil, ErrInvalidDate
		}
	}

	// Prioritaskan duration_days jika dikirim; jika tidak, baca end_date manual
	if req.DurationDays > 0 {
		if req.DurationDays > 365 {
			return nil, ErrInvalidInput
		}
		endDate = startDate.AddDate(0, 0, req.DurationDays-1)
	} else {
		endDate, err = time.ParseInLocation("2006-01-02", req.EndDate, wibZone)
		if err != nil {
			return nil, ErrInvalidDate
		}
		if endDate.Before(startDate) {
			return nil, ErrInvalidDate
		}
	}

	return s.repo.CreateCycle(ctx, strings.TrimSpace(req.Title), req.TotalBudget, startDate, endDate)
}

func (s *CycleService) GetActiveCycle(ctx context.Context) (*model.BudgetCycle, error) {
	return s.repo.GetActiveCycle(ctx)
}

func (s *CycleService) UpdateActiveCycle(ctx context.Context, req model.UpdateCycleRequest) (*model.BudgetCycle, error) {
	if req.Title == nil && req.TotalBudget == nil && req.DurationDays == nil {
		return nil, ErrInvalidInput
	}

	cycle, err := s.repo.GetActiveCycle(ctx)
	if err != nil {
		return nil, err
	}

	title := cycle.Title
	totalBudget := cycle.TotalBudget

	startDate, err := time.ParseInLocation("2006-01-02", cycle.StartDate, wibZone)
	if err != nil {
		return nil, err
	}
	endDate, err := time.ParseInLocation("2006-01-02", cycle.EndDate, wibZone)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" || len(trimmed) > 100 {
			return nil, ErrInvalidInput
		}
		title = trimmed
	}

	if req.TotalBudget != nil {
		if *req.TotalBudget <= 0 {
			return nil, ErrInvalidInput
		}
		totalBudget = *req.TotalBudget
	}

	if req.DurationDays != nil {
		if *req.DurationDays < 1 || *req.DurationDays > 365 {
			return nil, ErrInvalidInput
		}
		endDate = startDate.AddDate(0, 0, *req.DurationDays-1)
	}

	return s.repo.UpdateActiveCycle(ctx, cycle.ID, title, totalBudget, endDate)
}

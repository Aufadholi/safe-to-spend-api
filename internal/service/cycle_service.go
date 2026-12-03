package service

import (
	"context"
	"errors"
	"time"

	"github.com/Aufadholi/safe-to-spend-api/internal/model"
	"github.com/Aufadholi/safe-to-spend-api/internal/repository"
)

var ErrInvalidDate = errors.New("format tanggal harus YYYY-MM-DD dan end_date tidak boleh sebelum start_date")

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
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, ErrInvalidDate
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, ErrInvalidDate
	}

	if endDate.Before(startDate) {
		return nil, ErrInvalidDate
	}

	return s.repo.CreateCycle(ctx, req.Title, req.TotalBudget, startDate, endDate)
}

func (s *CycleService) GetActiveCycle(ctx context.Context) (*model.BudgetCycle, error) {
	return s.repo.GetActiveCycle(ctx)
}

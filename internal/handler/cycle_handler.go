package handler

import (
	"errors"
	"net/http"

	"github.com/Aufadholi/safe-to-spend-api/internal/model"
	"github.com/Aufadholi/safe-to-spend-api/internal/repository"
	"github.com/Aufadholi/safe-to-spend-api/internal/service"
	"github.com/gin-gonic/gin"
)

type CycleHandler struct {
	svc *service.CycleService
}

func NewCycleHandler(svc *service.CycleService) *CycleHandler {
	return &CycleHandler{svc: svc}
}

func (h *CycleHandler) GetCategories(c *gin.Context) {
	categories, err := h.svc.GetCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil daftar kategori"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": categories})
}

func (h *CycleHandler) CreateCycle(c *gin.Context) {
	var req model.CreateCycleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cycle, err := h.svc.CreateCycle(c.Request.Context(), req)
	if errors.Is(err, service.ErrInvalidDate) || errors.Is(err, service.ErrInvalidInput) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat siklus budget"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": cycle})
}

func (h *CycleHandler) UpdateActiveCycle(c *gin.Context) {
	var req model.UpdateCycleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cycle, err := h.svc.UpdateActiveCycle(c.Request.Context(), req)
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "belum ada siklus budget aktif"})
		return
	}
	if errors.Is(err, service.ErrInvalidInput) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memperbarui siklus budget"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": cycle})
}

func (h *CycleHandler) GetActiveCycle(c *gin.Context) {
	cycle, err := h.svc.GetActiveCycle(c.Request.Context())
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "belum ada siklus budget yang aktif"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil siklus aktif"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": cycle})
}

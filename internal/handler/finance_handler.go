package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Aufadholi/safe-to-spend-api/internal/model"
	"github.com/Aufadholi/safe-to-spend-api/internal/repository"
	"github.com/Aufadholi/safe-to-spend-api/internal/service"
	"github.com/gin-gonic/gin"
)

type FinanceHandler struct {
	svc *service.FinanceService
}

func NewFinanceHandler(svc *service.FinanceService) *FinanceHandler {
	return &FinanceHandler{svc: svc}
}

// --- Fixed Bills ---

func (h *FinanceHandler) AddFixedBill(c *gin.Context) {
	var req model.CreateFixedBillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bill, err := h.svc.AddFixedBill(c.Request.Context(), req)
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "buat siklus budget aktif terlebih dahulu"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menambah tagihan wajib"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": bill})
}

func (h *FinanceHandler) GetFixedBills(c *gin.Context) {
	bills, err := h.svc.GetActiveFixedBills(c.Request.Context())
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "belum ada siklus budget aktif"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil daftar tagihan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": bills})
}

func (h *FinanceHandler) ToggleFixedBillPaid(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tagihan tidak valid"})
		return
	}

	bill, err := h.svc.ToggleFixedBillPaid(c.Request.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "tagihan tidak ditemukan"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memperbarui status tagihan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": bill})
}

func (h *FinanceHandler) DeleteFixedBill(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tagihan tidak valid"})
		return
	}

	err = h.svc.DeleteFixedBill(c.Request.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "tagihan tidak ditemukan"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menghapus tagihan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tagihan berhasil dihapus"})
}

// --- Transactions ---

func (h *FinanceHandler) AddTransaction(c *gin.Context) {
	var req model.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := h.svc.AddTransaction(c.Request.Context(), req)
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "buat siklus budget aktif terlebih dahulu"})
		return
	}
	if errors.Is(err, repository.ErrInvalidCategory) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mencatat transaksi"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": tx})
}

func (h *FinanceHandler) GetTransactions(c *gin.Context) {
	txs, err := h.svc.GetActiveTransactions(c.Request.Context())
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "belum ada siklus budget aktif"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil daftar transaksi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": txs})
}

func (h *FinanceHandler) DeleteTransaction(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id transaksi tidak valid"})
		return
	}

	err = h.svc.DeleteTransaction(c.Request.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "transaksi tidak ditemukan"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menghapus transaksi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "transaksi berhasil dihapus"})
}

// --- Daily Summary (Safe-to-Spend) ---

func (h *FinanceHandler) GetDailySummary(c *gin.Context) {
	summary, err := h.svc.GetDailySummary(c.Request.Context())
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "belum ada siklus budget aktif"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menghitung ringkasan harian"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": summary})
}

package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/Aufadholi/safe-to-spend-api/internal/repository"
	"github.com/Aufadholi/safe-to-spend-api/internal/service"
	"github.com/gin-gonic/gin"
)

type ExportHandler struct {
	svc *service.ExportService
}

func NewExportHandler(svc *service.ExportService) *ExportHandler {
	return &ExportHandler{svc: svc}
}

func (h *ExportHandler) ExportExcel(c *gin.Context) {
	fileBytes, filename, err := h.svc.ExportActiveCycleExcel(c.Request.Context())
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "belum ada siklus budget aktif untuk di-export"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat file Excel"})
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(
		http.StatusOK,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		fileBytes,
	)
}

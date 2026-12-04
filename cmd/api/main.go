package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Aufadholi/safe-to-spend-api/internal/config"
	"github.com/Aufadholi/safe-to-spend-api/internal/database"
	"github.com/Aufadholi/safe-to-spend-api/internal/handler"
	"github.com/Aufadholi/safe-to-spend-api/internal/middleware"
	"github.com/Aufadholi/safe-to-spend-api/internal/repository"
	"github.com/Aufadholi/safe-to-spend-api/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	dbPool, err := database.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Gagal konek ke database: %v", err)
	}
	defer dbPool.Close()
	log.Println("Sukses terhubung ke PostgreSQL (Supabase)")

	// Dependency Injection: Repo -> Service -> Handler
	cycleRepo := repository.NewCycleRepository(dbPool)
	cycleSvc := service.NewCycleService(cycleRepo)
	cycleHandler := handler.NewCycleHandler(cycleSvc)

	financeRepo := repository.NewFinanceRepository(dbPool)
	financeSvc := service.NewFinanceService(cycleRepo, financeRepo)
	financeHandler := handler.NewFinanceHandler(financeSvc)

	exportSvc := service.NewExportService(financeSvc)
	exportHandler := handler.NewExportHandler(exportSvc)

	router := gin.Default()

	// Endpoint Publik (untuk health check Koyeb)
	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		if err := dbPool.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "database": "disconnected"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "connected"})
	})

	// Endpoint Terproteksi API Key
	v1 := router.Group("/api/v1")
	v1.Use(middleware.APIKeyAuthMiddleware(cfg.APIKey))
	{
		// Master & Siklus
		v1.GET("/categories", cycleHandler.GetCategories)
		v1.POST("/cycles", cycleHandler.CreateCycle)
		v1.GET("/cycles/active", cycleHandler.GetActiveCycle)
		v1.PATCH("/cycles/active", cycleHandler.UpdateActiveCycle)

		// Tagihan Wajib (Fixed Bills)
		v1.POST("/bills", financeHandler.AddFixedBill)
		v1.GET("/bills", financeHandler.GetFixedBills)
		v1.PATCH("/bills/:id/toggle-paid", financeHandler.ToggleFixedBillPaid)
		v1.DELETE("/bills/:id", financeHandler.DeleteFixedBill)

		// Transaksi Harian
		v1.POST("/transactions", financeHandler.AddTransaction)
		v1.GET("/transactions", financeHandler.GetTransactions)
		v1.DELETE("/transactions/:id", financeHandler.DeleteTransaction)

		// Otak Aplikasi: Safe-to-Spend Summary
		v1.GET("/summary", financeHandler.GetDailySummary)

		// Export Laporan Excel
		v1.GET("/export/excel", exportHandler.ExportExcel)
	}

	log.Printf("Server berjalan di http://localhost:%s", cfg.Port)
	if err := router.Run("0.0.0.0:" + cfg.Port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}

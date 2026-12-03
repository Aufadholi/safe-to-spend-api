package service

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

type ExportService struct {
	financeSvc *FinanceService
}

func NewExportService(financeSvc *FinanceService) *ExportService {
	return &ExportService{financeSvc: financeSvc}
}

func (s *ExportService) ExportActiveCycleExcel(ctx context.Context) ([]byte, string, error) {
	summary, err := s.financeSvc.GetDailySummary(ctx)
	if err != nil {
		return nil, "", err
	}

	bills, err := s.financeSvc.GetActiveFixedBills(ctx)
	if err != nil {
		return nil, "", err
	}

	txs, err := s.financeSvc.GetActiveTransactions(ctx)
	if err != nil {
		return nil, "", err
	}

	f := excelize.NewFile()
	defer f.Close()

	// Styling: Header tebal + latar abu muda, dan format ribuan (NumFmt 3 = "#,##0")
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#1E293B"}, Pattern: 1},
	})
	boldStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})
	currencyStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt: 3, // Format ribuan: 1,500,000
	})
	boldCurrencyStyle, _ := f.NewStyle(&excelize.Style{
		Font:   &excelize.Font{Bold: true},
		NumFmt: 3,
	})

	// ==========================================
	// SHEET 1: RINGKASAN & FIXED BILLS
	// ==========================================
	sheet1 := "Ringkasan"
	f.SetSheetName("Sheet1", sheet1)
	f.SetColWidth(sheet1, "A", "A", 28)
	f.SetColWidth(sheet1, "B", "B", 22)
	f.SetColWidth(sheet1, "C", "C", 16)

	f.SetCellValue(sheet1, "A1", "LAPORAN SAFE-TO-SPEND")
	f.SetCellStyle(sheet1, "A1", "A1", boldStyle)

	summaryRows := [][]interface{}{
		{"Siklus", summary.CycleTitle},
		{"Periode", fmt.Sprintf("%s s/d %s", summary.StartDate, summary.EndDate)},
		{"Total Budget", summary.TotalBudget},
		{"Total Tagihan Wajib", summary.TotalFixedBills},
		{"Dana Bersih Siklus", summary.NetCycleBudget},
		{"Total Pengeluaran", summary.TotalSpentCycle},
		{"Sisa Dana Siklus", summary.RemainingBudget},
		{"Jatah Aman Hari Ini", summary.SafeToSpendToday},
	}

	for i, row := range summaryRows {
		r := i + 3
		f.SetCellValue(sheet1, fmt.Sprintf("A%d", r), row[0])
		f.SetCellValue(sheet1, fmt.Sprintf("B%d", r), row[1])
		if i >= 2 { // Baris nominal rupiah
			f.SetCellStyle(sheet1, fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), currencyStyle)
		}
	}

	// Daftar Fixed Bills di bawah ringkasan
	billStartRow := 13
	f.SetCellValue(sheet1, fmt.Sprintf("A%d", billStartRow), "Tagihan Wajib")
	f.SetCellValue(sheet1, fmt.Sprintf("B%d", billStartRow), "Nominal (Rp)")
	f.SetCellValue(sheet1, fmt.Sprintf("C%d", billStartRow), "Status")
	f.SetCellStyle(sheet1, fmt.Sprintf("A%d", billStartRow), fmt.Sprintf("C%d", billStartRow), headerStyle)

	for i, b := range bills {
		r := billStartRow + 1 + i
		status := "Belum Lunas"
		if b.IsPaid {
			status = "Lunas"
		}
		f.SetCellValue(sheet1, fmt.Sprintf("A%d", r), b.Name)
		f.SetCellValue(sheet1, fmt.Sprintf("B%d", r), b.Amount)
		f.SetCellValue(sheet1, fmt.Sprintf("C%d", r), status)
		f.SetCellStyle(sheet1, fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), currencyStyle)
	}

	// ==========================================
	// SHEET 2: TRANSAKSI HARIAN
	// ==========================================
	sheet2 := "Transaksi"
	f.NewSheet(sheet2)
	f.SetColWidth(sheet2, "A", "A", 20)
	f.SetColWidth(sheet2, "B", "B", 18)
	f.SetColWidth(sheet2, "C", "C", 35)
	f.SetColWidth(sheet2, "D", "D", 18)

	headers := []string{"Waktu (WIB)", "Kategori", "Catatan", "Nominal (Rp)"}
	for idx, h := range headers {
		col, _ := excelize.ColumnNumberToName(idx + 1)
		f.SetCellValue(sheet2, fmt.Sprintf("%s1", col), h)
	}
	f.SetCellStyle(sheet2, "A1", "D1", headerStyle)

	for i, t := range txs {
		r := i + 2
		waktuWIB := t.TransactedAt.In(wibZone).Format("2006-01-02 15:04")
		f.SetCellValue(sheet2, fmt.Sprintf("A%d", r), waktuWIB)
		f.SetCellValue(sheet2, fmt.Sprintf("B%d", r), t.CategoryName)
		f.SetCellValue(sheet2, fmt.Sprintf("C%d", r), t.Note)
		f.SetCellValue(sheet2, fmt.Sprintf("D%d", r), t.Amount)
		f.SetCellStyle(sheet2, fmt.Sprintf("D%d", r), fmt.Sprintf("D%d", r), currencyStyle)
	}

	// Baris Total menggunakan rumus SUM asli Excel
	totalRow := len(txs) + 2
	f.SetCellValue(sheet2, fmt.Sprintf("C%d", totalRow), "TOTAL PENGELUARAN")
	f.SetCellStyle(sheet2, fmt.Sprintf("C%d", totalRow), fmt.Sprintf("C%d", totalRow), boldStyle)
	if len(txs) > 0 {
		f.SetCellFormula(sheet2, fmt.Sprintf("D%d", totalRow), fmt.Sprintf("=SUM(D2:D%d)", totalRow-1))
	} else {
		f.SetCellValue(sheet2, fmt.Sprintf("D%d", totalRow), 0)
	}
	f.SetCellStyle(sheet2, fmt.Sprintf("D%d", totalRow), fmt.Sprintf("D%d", totalRow), boldCurrencyStyle)

	// Tulis ke buffer memori
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, "", err
	}

	safeTitle := strings.ReplaceAll(strings.ToLower(summary.CycleTitle), " ", "-")
	filename := fmt.Sprintf("safe-to-spend-%s.xlsx", safeTitle)
	return buf.Bytes(), filename, nil
}

package handlers

import (
	"fmt"
	"net/http"
	"time"

	"ic-plus-backend/services"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
)

type LaporanHandler struct {
	service *services.LaporanService
}

func NewLaporanHandler(service *services.LaporanService) *LaporanHandler {
	return &LaporanHandler{service: service}
}

// GetLaporanKunjungan returns statistical report of visits, ANC, KB, Imunisasi, and medicines
func (h *LaporanHandler) GetLaporanKunjungan(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	data, err := h.service.GetLaporanKunjungan(c.Request.Context(), startDate, endDate)
	if err != nil {
		utils.InternalError(c, "Gagal memuat laporan: "+err.Error())
		return
	}

	utils.SuccessResponse(c, "Berhasil memuat laporan kunjungan klinik", data)
}

// ExportLaporanCSV exports summary report in CSV format
func (h *LaporanHandler) ExportLaporanCSV(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	data, err := h.service.GetLaporanKunjungan(c.Request.Context(), startDate, endDate)
	if err != nil {
		utils.InternalError(c, "Gagal mengekspor laporan: "+err.Error())
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=laporan-klinik-%s.csv", time.Now().Format("20060102")))
	c.Header("Content-Type", "text/csv; charset=utf-8")

	csvContent := "LAPORAN REKAPITULASI KLINIK INDAH CARE PLUS (IC+)\n"
	csvContent += fmt.Sprintf("Periode: %s s/d %s\n\n", startDate, endDate)
	csvContent += "KATEGORI PELAYANAN,JUMLAH KUNJUNGAN\n"
	csvContent += fmt.Sprintf("Pemeriksaan Kehamilan (ANC),%d\n", data.TotalANC)
	csvContent += fmt.Sprintf("Pelayanan KB,%d\n", data.TotalKB)
	csvContent += fmt.Sprintf("Pelayanan Imunisasi,%d\n", data.TotalImunisasi)
	csvContent += fmt.Sprintf("Pelayanan Nifas (PNC),%d\n", data.TotalNifas)
	csvContent += fmt.Sprintf("Pemeriksaan Umum,%d\n", data.TotalUmum)
	csvContent += fmt.Sprintf("TOTAL KUNJUNGAN,%d\n\n", data.TotalKunjungan)

	csvContent += "BREAKDOWN METODE KB,JUMLAH AKSEPTOR\n"
	for met, count := range data.BreakdownMetodeKB {
		csvContent += fmt.Sprintf("%s,%d\n", met, count)
	}

	csvContent += "\nTOP VAKSIN DIBERIKAN,DOSIS\n"
	for _, v := range data.TopVaksin {
		csvContent += fmt.Sprintf("%s,%d\n", v.Nama, v.Jumlah)
	}

	csvContent += "\nTOP OBAT DISPENSING,JUMLAH\n"
	for _, o := range data.TopObatKeluar {
		csvContent += fmt.Sprintf("%s,%d\n", o.Nama, o.Jumlah)
	}

	c.String(http.StatusOK, csvContent)
}

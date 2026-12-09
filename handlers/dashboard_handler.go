package handlers

import (
	"time"

	"ic-plus-backend/repositories"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	antrianRepo repositories.AntrianRepo
	invRepo     repositories.InventoriRepo
	pasienRepo  repositories.PasienRepo
	klinikRepo  repositories.KlinikRepo
	jadwalRepo  repositories.JadwalRepo
	billingRepo repositories.BillingRepo
}

func NewDashboardHandler(
	ar repositories.AntrianRepo,
	ir repositories.InventoriRepo,
	pr repositories.PasienRepo,
	kr repositories.KlinikRepo,
	jr repositories.JadwalRepo,
	br repositories.BillingRepo,
) *DashboardHandler {
	return &DashboardHandler{
		antrianRepo: ar,
		invRepo:     ir,
		pasienRepo:  pr,
		klinikRepo:  kr,
		jadwalRepo:  jr,
		billingRepo: br,
	}
}

func (h *DashboardHandler) GetStats(c *gin.Context) {
	ctx := c.Request.Context()
	loc, _ := time.LoadLocation("Asia/Jakarta")
	if loc == nil {
		loc = time.Local
	}
	todayStr := time.Now().In(loc).Format("2006-01-02")

	total, waiting, done, err := h.antrianRepo.GetDashboardStats(ctx, todayStr)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil statistik")
		return
	}

	critical, _ := h.invRepo.CountCritical(ctx)
	_, totalPatients, _ := h.pasienRepo.FindAll(ctx, "", 1, 0)
	klinikStatus := h.klinikRepo.GetStatusString(ctx)
	obatKritis, _ := h.invRepo.GetCriticalMedicines(ctx)
	jadwalHariIni, _ := h.jadwalRepo.FindTodaySchedules(ctx, todayStr)
	weeklyVisits, _ := h.antrianRepo.GetWeeklyVisitCounts(ctx, 7)
	stockSummary, _ := h.invRepo.GetStockStatusSummary(ctx)

	var revStats interface{}
	if h.billingRepo != nil {
		revStats, _ = h.billingRepo.GetRevenueStats(ctx)
	}

	utils.SuccessResponse(c, "Berhasil", gin.H{
		"total_pasien_hari_ini":  total,
		"antrian_menunggu":       waiting,
		"antrian_selesai":        done,
		"stok_obat_kritis":       critical,
		"klinik_status":          klinikStatus,
		"total_pasien_terdaftar": totalPatients,
		"obat_kritis":            obatKritis,
		"jadwal_hari_ini":        jadwalHariIni,
		"weekly_visits":          weeklyVisits,
		"stock_summary":          stockSummary,
		"revenue_stats":          revStats,
	})
}



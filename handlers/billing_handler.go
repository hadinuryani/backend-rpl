package handlers

import (
	"strconv"

	"ic-plus-backend/dto"
	"ic-plus-backend/repositories"
	"ic-plus-backend/services"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
)

type BillingHandler struct {
	billingService *services.BillingService
	pasienRepo     repositories.PasienRepo
}

func NewBillingHandler(billingService *services.BillingService, pasienRepo repositories.PasienRepo) *BillingHandler {
	return &BillingHandler{
		billingService: billingService,
		pasienRepo:     pasienRepo,
	}
}

// === TARIF LAYANAN (Bidan only / Public for examination) ===

func (h *BillingHandler) GetTarifLayanan(c *gin.Context) {
	aktifOnly := c.DefaultQuery("aktif_only", "1") == "1"
	tarif, err := h.billingService.GetTarifLayanan(c.Request.Context(), aktifOnly)
	if err != nil {
		utils.InternalError(c, "Gagal memuat tarif layanan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Berhasil", tarif)
}

func (h *BillingHandler) CreateTarifLayanan(c *gin.Context) {
	var req dto.CreateTarifLayananRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid: "+err.Error())
		return
	}
	id, err := h.billingService.CreateTarifLayanan(c.Request.Context(), req)
	if err != nil {
		utils.InternalError(c, "Gagal menyimpan tarif layanan: "+err.Error())
		return
	}
	utils.CreatedResponse(c, "Tarif layanan berhasil ditambahkan", gin.H{"id": id})
}

func (h *BillingHandler) UpdateTarifLayanan(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "ID tidak valid")
		return
	}
	var req dto.UpdateTarifLayananRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid: "+err.Error())
		return
	}
	if err := h.billingService.UpdateTarifLayanan(c.Request.Context(), id, req); err != nil {
		utils.InternalError(c, "Gagal memperbarui tarif layanan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Tarif layanan berhasil diperbarui", nil)
}

func (h *BillingHandler) DeleteTarifLayanan(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "ID tidak valid")
		return
	}
	if err := h.billingService.DeleteTarifLayanan(c.Request.Context(), id); err != nil {
		utils.InternalError(c, "Gagal menonaktifkan tarif layanan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Tarif layanan berhasil dinonaktifkan", nil)
}

// === TAGIHAN / KASIR (Bidan) ===

func (h *BillingHandler) GetAllTagihan(c *gin.Context) {
	status := c.DefaultQuery("status", "semua")
	search := c.Query("search")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	tagihanList, err := h.billingService.GetAllTagihan(c.Request.Context(), status, search, limit, offset)
	if err != nil {
		utils.InternalError(c, "Gagal memuat daftar tagihan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Berhasil", tagihanList)
}

func (h *BillingHandler) GetTagihanByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "ID tidak valid")
		return
	}
	tagihan, err := h.billingService.GetTagihanByID(c.Request.Context(), id)
	if err != nil {
		utils.InternalError(c, "Gagal memuat detail tagihan: "+err.Error())
		return
	}
	if tagihan == nil {
		utils.NotFound(c, "Tagihan tidak ditemukan")
		return
	}
	utils.SuccessResponse(c, "Berhasil", tagihan)
}

func (h *BillingHandler) CreateManualTagihan(c *gin.Context) {
	var req dto.CreateTagihanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid: "+err.Error())
		return
	}
	id, err := h.billingService.CreateManualTagihan(c.Request.Context(), req)
	if err != nil {
		utils.InternalError(c, "Gagal membuat tagihan: "+err.Error())
		return
	}
	utils.CreatedResponse(c, "Tagihan berhasil dibuat", gin.H{"id": id})
}

func (h *BillingHandler) BayarTagihan(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "ID tidak valid")
		return
	}
	var req dto.BayarTagihanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data pembayaran tidak valid: "+err.Error())
		return
	}
	if err := h.billingService.BayarTagihan(c.Request.Context(), id, req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	utils.SuccessResponse(c, "Pembayaran berhasil diproses!", nil)
}

func (h *BillingHandler) GetRevenueStats(c *gin.Context) {
	stats, err := h.billingService.GetRevenueStats(c.Request.Context())
	if err != nil {
		utils.InternalError(c, "Gagal memuat statistik keuangan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Berhasil", stats)
}

// === TAGIHAN PASIEN (Patient Portal) ===

func (h *BillingHandler) GetMyTagihan(c *gin.Context) {
	userID := c.GetInt("user_id")
	pasien, err := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Data pasien tidak ditemukan")
		return
	}

	tagihanList, err := h.billingService.GetTagihanByPasienID(c.Request.Context(), pasien.ID)
	if err != nil {
		utils.InternalError(c, "Gagal memuat riwayat tagihan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Berhasil", tagihanList)
}

func (h *BillingHandler) GetMyTagihanByID(c *gin.Context) {
	userID := c.GetInt("user_id")
	pasien, err := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Data pasien tidak ditemukan")
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "ID tidak valid")
		return
	}

	tagihan, err := h.billingService.GetTagihanByID(c.Request.Context(), id)
	if err != nil {
		utils.InternalError(c, "Gagal memuat detail tagihan: "+err.Error())
		return
	}
	if tagihan == nil {
		utils.NotFound(c, "Tagihan tidak ditemukan")
		return
	}

	// Security: verify patient ownership
	if tagihan.PasienID != pasien.ID {
		utils.Forbidden(c, "Anda tidak memiliki akses ke tagihan ini")
		return
	}

	utils.SuccessResponse(c, "Berhasil", tagihan)
}

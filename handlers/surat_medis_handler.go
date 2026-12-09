package handlers

import (
	"strings"

	"ic-plus-backend/dto"
	"ic-plus-backend/repositories"
	"ic-plus-backend/services"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type SuratMedisHandler struct {
	service    *services.SuratMedisService
	pasienRepo repositories.PasienRepo
	bidanRepo  repositories.BidanRepo
	validate   *validator.Validate
}

func NewSuratMedisHandler(service *services.SuratMedisService, pasienRepo repositories.PasienRepo, bidanRepo repositories.BidanRepo) *SuratMedisHandler {
	return &SuratMedisHandler{
		service:    service,
		pasienRepo: pasienRepo,
		bidanRepo:  bidanRepo,
		validate:   validator.New(),
	}
}

// Create generates a new official medical letter (Bidan only)
func (h *SuratMedisHandler) Create(c *gin.Context) {
	userID := c.GetInt("user_id")
	bidanID, err := h.bidanRepo.FindBidanIDByUserID(c.Request.Context(), userID)
	if err != nil {
		utils.InternalError(c, "Bidan tidak ditemukan")
		return
	}

	var req dto.CreateSuratMedisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid: "+err.Error())
		return
	}
	utils.TrimStrings(&req.JenisSurat, &req.NoRM, &req.TanggalSurat, &req.Keperluan)
	req.JenisSurat = strings.ToLower(req.JenisSurat)
	if err := h.validate.Struct(req); err != nil {
		utils.ValidationErrorResponse(c, "Validasi gagal", err.Error())
		return
	}

	surat, err := h.service.Create(c.Request.Context(), bidanID, req)
	if err != nil {
		utils.InternalError(c, "Gagal membuat surat medis: "+err.Error())
		return
	}

	utils.CreatedResponse(c, "Surat medis berhasil diterbitkan", surat)
}

// GetByID returns a specific medical letter
func (h *SuratMedisHandler) GetByID(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 {
		return
	}

	surat, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil || surat == nil {
		utils.NotFound(c, "Surat medis tidak ditemukan")
		return
	}

	// IDOR check for patient
	role := c.GetString("role")
	if role == "pasien" {
		userID := c.GetInt("user_id")
		pasien, err := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
		if err != nil || pasien == nil || pasien.ID != surat.PasienID {
			utils.Forbidden(c, "Anda tidak memiliki akses ke dokumen ini")
			return
		}
	}

	utils.SuccessResponse(c, "Berhasil", surat)
}

// GetMySurat returns medical letters for the logged-in patient
func (h *SuratMedisHandler) GetMySurat(c *gin.Context) {
	userID := c.GetInt("user_id")
	pasien, err := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Profil pasien tidak ditemukan")
		return
	}

	list, err := h.service.GetMySurat(c.Request.Context(), pasien.ID)
	if err != nil {
		utils.InternalError(c, "Gagal memuat surat medis: "+err.Error())
		return
	}

	utils.SuccessResponse(c, "Berhasil", list)
}

// GetAll returns list of all medical letters for bidan
func (h *SuratMedisHandler) GetAll(c *gin.Context) {
	jenis := strings.TrimSpace(c.Query("jenis"))
	search := strings.TrimSpace(c.Query("search"))
	p := utils.GetPaginationParams(c)

	list, total, err := h.service.GetAll(c.Request.Context(), jenis, search, p.Limit, p.Offset)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil daftar surat: "+err.Error())
		return
	}

	utils.PaginatedResponse(c, "Berhasil", list, utils.BuildMeta(total, p))
}

// Delete removes a medical letter
func (h *SuratMedisHandler) Delete(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 {
		return
	}

	err := h.service.Delete(c.Request.Context(), id)
	if err != nil {
		utils.InternalError(c, "Gagal menghapus surat: "+err.Error())
		return
	}

	utils.SuccessResponse(c, "Surat berhasil dihapus", nil)
}

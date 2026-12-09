package handlers

import (
	"context"
	"strings"

	"ic-plus-backend/dto"
	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
	"ic-plus-backend/services"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type RekamMedisHandler struct {
	service    *services.RekamMedisService
	repo       repositories.RekamMedisRepo
	pasienRepo repositories.PasienRepo
	bidanRepo  repositories.BidanRepo
	klinikRepo repositories.KlinikRepo
	validate   *validator.Validate
}

func NewRekamMedisHandler(svc *services.RekamMedisService, repo repositories.RekamMedisRepo, pr repositories.PasienRepo, bidanRepo repositories.BidanRepo, klinikRepo repositories.KlinikRepo) *RekamMedisHandler {
	return &RekamMedisHandler{service: svc, repo: repo, pasienRepo: pr, bidanRepo: bidanRepo, klinikRepo: klinikRepo, validate: validator.New()}
}

func (h *RekamMedisHandler) Create(c *gin.Context) {
	userID := c.GetInt("user_id")
	bidanID, err := h.bidanRepo.FindBidanIDByUserID(c.Request.Context(), userID)
	if err != nil { utils.InternalError(c, "Bidan tidak ditemukan"); return }

	clinicStatus := h.klinikRepo.GetStatusString(c.Request.Context())
	if clinicStatus == "tutup" {
		utils.BadRequest(c, "Klinik sedang tutup. Tidak dapat memproses pemeriksaan saat klinik tutup.")
		return
	}

	var req dto.CreateRekamMedisRequest
	if err := c.ShouldBindJSON(&req); err != nil { utils.BadRequest(c, "Data tidak valid"); return }
	utils.TrimStrings(
		&req.KategoriKunjungan, &req.KeluhanUtama, &req.Tindakan,
		&req.TekananDarah, &req.KondisiJanin, &req.CatatanTambahan,
		&req.Saran, &req.LayananNama, &req.TanggalKontrol,
		&req.CatatanKontrol, &req.MetodePembayaran, &req.CatatanPembayaran,
	)
	for i := range req.Resep {
		utils.TrimStrings(&req.Resep[i].Dosis, &req.Resep[i].AturanPakai, &req.Resep[i].Catatan)
	}
	if err := h.validate.Struct(req); err != nil { utils.ValidationErrorResponse(c, "Validasi gagal", err.Error()); return }

	rmID, resepID, tagihanID, err := h.service.CreateWithResep(c.Request.Context(), bidanID, req)
	if err != nil { utils.InternalError(c, "Gagal: "+err.Error()); return }
	utils.CreatedResponse(c, "Rekam medis disimpan, antrian selesai", gin.H{
		"rekam_medis_id": rmID,
		"resep_id":       resepID,
		"tagihan_id":     tagihanID,
	})
}

func (h *RekamMedisHandler) GetByID(c *gin.Context) {
	id := parseID(c, "id"); if id == 0 { return }
	rm, err := h.repo.FindByID(c.Request.Context(), id)
	if err != nil || rm == nil { utils.NotFound(c, "Rekam medis tidak ditemukan"); return }

	// IDOR protection: pasien can only view their own medical record
	role := c.GetString("role")
	if role == "pasien" {
		userID := c.GetInt("user_id")
		pasien, err := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
		if err != nil || pasien == nil || pasien.ID != rm.PasienID {
			utils.Forbidden(c, "Anda tidak memiliki izin untuk melihat rekam medis ini")
			return
		}
	}

	resep, _ := h.repo.FindResepByRekamMedisID(c.Request.Context(), id)
	utils.SuccessResponse(c, "Berhasil", gin.H{"rekam_medis": rm, "resep": resep})
}

type rmWithResep struct {
	models.RekamMedis
	Resep []models.DetailResep `json:"resep"`
}

func (h *RekamMedisHandler) enrichWithResep(ctx context.Context, list []models.RekamMedis) []rmWithResep {
	enriched := make([]rmWithResep, 0, len(list))
	for _, rm := range list {
		item := rmWithResep{RekamMedis: rm}
		resep, _ := h.repo.FindResepByRekamMedisID(ctx, rm.ID)
		if resep != nil && len(resep.Details) > 0 {
			item.Resep = resep.Details
		}
		enriched = append(enriched, item)
	}
	return enriched
}

// GetAll returns paginated medical records for midwife archive with optional search & kategori filter.
func (h *RekamMedisHandler) GetAll(c *gin.Context) {
	search := strings.TrimSpace(c.DefaultQuery("search", ""))
	kategori := strings.TrimSpace(c.DefaultQuery("kategori", ""))
	p := utils.GetPaginationParams(c)

	list, total, err := h.repo.FindAll(c.Request.Context(), search, kategori, p.Limit, p.Offset)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil arsip rekam medis")
		return
	}

	utils.PaginatedResponse(c, "Berhasil", h.enrichWithResep(c.Request.Context(), list), utils.BuildMeta(total, p))
}

func (h *RekamMedisHandler) GetMyRekamMedis(c *gin.Context) {
	userID := c.GetInt("user_id")
	pasien, _ := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
	if pasien == nil { utils.NotFound(c, "Profil tidak ditemukan"); return }
	p := utils.GetPaginationParams(c)
	list, total, err := h.repo.FindByPasienID(c.Request.Context(), pasien.ID, p.Limit, p.Offset)
	if err != nil { utils.InternalError(c, "Gagal mengambil data"); return }

	utils.PaginatedResponse(c, "Berhasil", h.enrichWithResep(c.Request.Context(), list), utils.BuildMeta(total, p))
}

func (h *RekamMedisHandler) Update(c *gin.Context) {
	id := parseID(c, "id"); if id == 0 { return }
	var req dto.UpdateRekamMedisRequest
	if err := c.ShouldBindJSON(&req); err != nil { utils.BadRequest(c, "Data tidak valid"); return }
	utils.TrimStrings(&req.KategoriKunjungan, &req.KeluhanUtama, &req.TekananDarah, &req.KondisiJanin, &req.CatatanTambahan)
	if err := h.validate.Struct(req); err != nil { utils.ValidationErrorResponse(c, "Validasi gagal", err.Error()); return }
	existing, findErr := h.repo.FindByID(c.Request.Context(), id)
	if findErr != nil || existing == nil { utils.NotFound(c, "Rekam medis tidak ditemukan"); return }
	keluhan := existing.KeluhanUtama
	if req.KeluhanUtama != "" { keluhan = req.KeluhanUtama }
	var td, kj, ct *string
	if req.TekananDarah != "" { td = &req.TekananDarah }
	if req.KondisiJanin != "" { kj = &req.KondisiJanin }
	if req.CatatanTambahan != "" { ct = &req.CatatanTambahan }
	err := h.repo.Update(c.Request.Context(), id, keluhan, td, req.BeratBadan, req.TinggiFundusUteri, kj, ct)
	if err != nil { utils.InternalError(c, "Gagal memperbarui"); return }
	utils.SuccessResponse(c, "Berhasil diperbarui", nil)
}

// GetRekamMedisByPasienID returns all rekam medis for a given patient (used by bidan).
func (h *RekamMedisHandler) GetRekamMedisByPasienID(c *gin.Context) {
	pasienID := parseID(c, "id")
	if pasienID == 0 { return }

	p := utils.GetPaginationParams(c)
	list, total, err := h.repo.FindByPasienID(c.Request.Context(), pasienID, p.Limit, p.Offset)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil data rekam medis")
		return
	}

	utils.PaginatedResponse(c, "Berhasil", h.enrichWithResep(c.Request.Context(), list), utils.BuildMeta(total, p))
}


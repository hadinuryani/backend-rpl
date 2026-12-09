package handlers

import (
	"encoding/json"
	"strings"

	"ic-plus-backend/repositories"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
)

type KlinikHandler struct {
	repo              repositories.KlinikRepo
	bidanRepo         repositories.BidanRepo
	pengaturanRepo    repositories.PengaturanRepo
	jadwalPraktikRepo repositories.JadwalPraktikRepo
}

func NewKlinikHandler(
	repo repositories.KlinikRepo,
	bidanRepo repositories.BidanRepo,
	pengaturanRepo repositories.PengaturanRepo,
	jadwalPraktikRepo repositories.JadwalPraktikRepo,
) *KlinikHandler {
	return &KlinikHandler{
		repo:              repo,
		bidanRepo:         bidanRepo,
		pengaturanRepo:    pengaturanRepo,
		jadwalPraktikRepo: jadwalPraktikRepo,
	}
}

func (h *KlinikHandler) GetStatus(c *gin.Context) {
	status, catatan, err := h.repo.GetStatus(c.Request.Context())
	if err != nil {
		utils.SuccessResponse(c, "Berhasil", gin.H{"status": "tutup", "catatan": ""})
		return
	}
	utils.SuccessResponse(c, "Berhasil", gin.H{"status": status, "catatan": catatan})
}

func (h *KlinikHandler) SetStatus(c *gin.Context) {
	var req struct {
		Status  string `json:"status" binding:"required"`
		Catatan string `json:"catatan"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid")
		return
	}
	utils.TrimStrings(&req.Status, &req.Catatan)
	req.Status = strings.ToLower(req.Status)
	validStatuses := map[string]bool{
		"buka":      true,
		"darurat":   true,
		"istirahat": true,
		"tutup":     true,
		"libur":     true,
	}
	if !validStatuses[req.Status] {
		utils.BadRequest(c, "Status harus 'buka', 'darurat', 'istirahat', 'tutup', atau 'libur'")
		return
	}

	userID := c.GetInt("user_id")
	bidanID, err := h.bidanRepo.FindBidanIDByUserID(c.Request.Context(), userID)
	if err != nil {
		utils.InternalError(c, "Bidan tidak ditemukan")
		return
	}

	if err := h.repo.SetStatus(c.Request.Context(), bidanID, req.Status, req.Catatan); err != nil {
		utils.InternalError(c, "Gagal memperbarui status: "+err.Error())
		return
	}

	utils.SuccessResponse(c, "Status klinik berhasil diperbarui", gin.H{"status": req.Status, "catatan": req.Catatan})
}

// GetPublicClinicData combines clinic status, public settings, weekly schedule, and holidays for landing page & patient portal.
func (h *KlinikHandler) GetPublicClinicData(c *gin.Context) {
	ctx := c.Request.Context()
	status, catatan, err := h.repo.GetStatus(ctx)
	if err != nil {
		status = "buka"
	}

	var parsedSettings map[string]interface{}
	var rawSettings map[string]string
	if h.pengaturanRepo != nil {
		rawSettings, _ = h.pengaturanRepo.GetAll(ctx)
		if rawJSON, ok := rawSettings["clinic_settings_json"]; ok && rawJSON != "" {
			_ = json.Unmarshal([]byte(rawJSON), &parsedSettings)
		}
	}

	var weekly interface{}
	var holidays interface{}
	if h.jadwalPraktikRepo != nil {
		weekly, _ = h.jadwalPraktikRepo.GetWeekly(ctx)
		holidays, _ = h.jadwalPraktikRepo.GetHolidays(ctx)
	}

	utils.SuccessResponse(c, "Berhasil", gin.H{
		"status_klinik":   status,
		"catatan":         catatan,
		"settings":        parsedSettings,
		"raw_settings":    rawSettings,
		"weekly_schedule": weekly,
		"holidays":        holidays,
	})
}

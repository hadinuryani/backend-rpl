package handlers

import (
	"encoding/json"
	"fmt"

	"ic-plus-backend/repositories"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
)

type PengaturanHandler struct {
	pengaturanRepo repositories.PengaturanRepo
}

func NewPengaturanHandler(pengaturanRepo repositories.PengaturanRepo) *PengaturanHandler {
	return &PengaturanHandler{pengaturanRepo: pengaturanRepo}
}

// GetAll returns clinic configuration (nested settings JSON merged with key-value rows).
func (h *PengaturanHandler) GetAll(c *gin.Context) {
	allMap, err := h.pengaturanRepo.GetAll(c.Request.Context())
	if err != nil {
		utils.InternalError(c, "Gagal memuat pengaturan klinik: "+err.Error())
		return
	}

	var parsedSettings map[string]interface{}
	if rawJSON, ok := allMap["clinic_settings_json"]; ok && rawJSON != "" {
		_ = json.Unmarshal([]byte(rawJSON), &parsedSettings)
	}

	utils.SuccessResponse(c, "Berhasil", gin.H{
		"settings": parsedSettings,
		"keys":     allMap,
	})
}

// UpdateBulk stores the complete clinic settings JSON and syncs flat settings keys for TV display / scheduler.
func (h *PengaturanHandler) UpdateBulk(c *gin.Context) {
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.BadRequest(c, "Format JSON pengaturan tidak valid")
		return
	}

	rawBytes, err := json.Marshal(body)
	if err != nil {
		utils.BadRequest(c, "Gagal memproses pengaturan")
		return
	}

	ctx := c.Request.Context()
	if err := h.pengaturanRepo.Upsert(ctx, "clinic_settings_json", string(rawBytes)); err != nil {
		utils.InternalError(c, "Gagal menyimpan pengaturan klinik: "+err.Error())
		return
	}

	mirrorString := func(payloadKey, dbKey string) {
		if v, ok := body[payloadKey]; ok && v != nil {
			_ = h.pengaturanRepo.Upsert(ctx, dbKey, fmt.Sprintf("%v", v))
		}
	}

	mirrorString("clinicName", "nama_klinik")
	mirrorString("address", "alamat_klinik")
	mirrorString("phone", "telepon_klinik")
	mirrorString("runningText", "running_text_antrian")
	mirrorString("voiceCallEnabled", "suara_aktif")
	mirrorString("suara_loket_nama", "suara_loket_nama")

	utils.SuccessResponse(c, "Pengaturan klinik berhasil disimpan", body)
}

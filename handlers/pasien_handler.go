package handlers

import (
	"strings"
	"time"

	"ic-plus-backend/dto"
	"ic-plus-backend/repositories"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type PasienHandler struct {
	repo           repositories.PasienRepo
	pengaturanRepo repositories.PengaturanRepo
	validate       *validator.Validate
}

func NewPasienHandler(repo repositories.PasienRepo, pengaturanRepo repositories.PengaturanRepo) *PasienHandler {
	return &PasienHandler{repo: repo, pengaturanRepo: pengaturanRepo, validate: validator.New()}
}

func (h *PasienHandler) GetProfile(c *gin.Context) {
	userID := c.GetInt("user_id")
	pasien, err := h.repo.FindByUserID(c.Request.Context(), userID)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Profil pasien tidak ditemukan")
		return
	}
	utils.SuccessResponse(c, "Berhasil", pasien)
}

func (h *PasienHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetInt("user_id")
	var req dto.UpdatePasienRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid")
		return
	}
	utils.TrimStrings(
		&req.NamaLengkap, &req.NIK, &req.TanggalLahir, &req.JenisKelamin,
		&req.KategoriPasien, &req.Alamat, &req.KontakDaruratNama,
		&req.KontakDaruratHp, &req.NamaSuami, &req.NoWa,
		&req.GolonganDarah, &req.RiwayatAlergi,
	)
	req.KategoriPasien = strings.ToLower(req.KategoriPasien)
	if err := h.validate.Struct(req); err != nil {
		utils.ValidationErrorResponse(c, "Validasi gagal", err.Error())
		return
	}
	if req.NIK != "" && len(req.NIK) != 16 {
		utils.BadRequest(c, "NIK harus berupa 16 digit")
		return
	}

	pasien, err := h.repo.FindByUserID(c.Request.Context(), userID)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Profil pasien tidak ditemukan")
		return
	}

	nama := pasien.NamaLengkap
	if req.NamaLengkap != "" { nama = req.NamaLengkap }
	tglLahir := pasien.TanggalLahir
	if req.TanggalLahir != "" {
		t, err := time.Parse("2006-01-02", req.TanggalLahir)
		if err != nil {
			utils.BadRequest(c, "Format tanggal lahir tidak valid")
			return
		}
		if t.After(time.Now()) {
			utils.BadRequest(c, "Tanggal lahir tidak boleh di masa depan")
			return
		}
		tglLahir = t
	}
	jk := pasien.JenisKelamin
	if req.JenisKelamin != "" {
		jk = strings.ToLower(strings.TrimSpace(req.JenisKelamin))
		if jk != "laki-laki" {
			jk = "perempuan"
		}
	}
	alamat := ""
	if pasien.Alamat != nil { alamat = *pasien.Alamat }
	if req.Alamat != "" { alamat = req.Alamat }
	noWa := pasien.NoWa
	if req.NoWa != "" { noWa = req.NoWa }
	var golDarah *string
	if req.GolonganDarah != "" {
		golDarah = &req.GolonganDarah
	} else {
		golDarah = pasien.GolonganDarah
	}

	var nik *string
	if req.NIK != "" {
		nik = &req.NIK
	} else {
		nik = pasien.NIK
	}

	var kat *string
	if req.KategoriPasien != "" {
		kat = &req.KategoriPasien
	}

	var alergiVal *string
	if req.RiwayatAlergi != "" {
		alergiVal = &req.RiwayatAlergi
	} else {
		alergiVal = pasien.RiwayatAlergi
	}

	err = h.repo.UpdateDetail(c.Request.Context(), pasien.ID, nama, tglLahir, jk, alamat, noWa, golDarah, nik, kat, alergiVal)
	if err != nil {
		utils.InternalError(c, "Gagal memperbarui profil: "+err.Error())
		return
	}

	if req.KontakDaruratNama != "" || req.KontakDaruratHp != "" || req.NamaSuami != "" {
		var kdNama, kdHp, suami *string
		if req.KontakDaruratNama != "" { kdNama = &req.KontakDaruratNama }
		if req.KontakDaruratHp != "" { kdHp = &req.KontakDaruratHp }
		if req.NamaSuami != "" { suami = &req.NamaSuami }
		_ = h.repo.UpdateExtendedProfile(c.Request.Context(), pasien.ID, kdNama, kdHp, suami)
	}

	refreshed, _ := h.repo.FindByUserID(c.Request.Context(), userID)
	utils.SuccessResponse(c, "Profil berhasil diperbarui", refreshed)
}

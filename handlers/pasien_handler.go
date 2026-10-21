package handlers

import (
	"fmt"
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
	if err := h.validate.Struct(req); err != nil {
		utils.ValidationErrorResponse(c, "Validasi gagal", err.Error())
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
		tglLahir = t
	}
	jk := pasien.JenisKelamin
	if req.JenisKelamin != "" { jk = req.JenisKelamin }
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
	utils.SuccessResponse(c, "Profil berhasil diperbarui", nil)
}

// GetKartuDigital returns digital patient ID card info with barcode/QR code data.
func (h *PasienHandler) GetKartuDigital(c *gin.Context) {
	userID := c.GetInt("user_id")
	pasien, err := h.repo.FindByUserID(c.Request.Context(), userID)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Profil pasien tidak ditemukan")
		return
	}

	namaKlinik := "Klinik Indah Care Plus"
	alamatKlinik := "Jl. Indah Care No. 45, Jakarta"
	if h.pengaturanRepo != nil {
		if val, err := h.pengaturanRepo.GetByKey(c.Request.Context(), "nama_klinik"); err == nil && val != "" {
			namaKlinik = val
		}
		if val, err := h.pengaturanRepo.GetByKey(c.Request.Context(), "alamat_klinik"); err == nil && val != "" {
			alamatKlinik = val
		}
	}

	noRM := fmt.Sprintf("RM-%05d", pasien.ID)
	if pasien.NoRM != nil && *pasien.NoRM != "" {
		noRM = *pasien.NoRM
	}
	nik := ""
	if pasien.NIK != nil {
		nik = *pasien.NIK
	}
	alamat := ""
	if pasien.Alamat != nil {
		alamat = *pasien.Alamat
	}
	golDarah := "-"
	if pasien.GolonganDarah != nil && *pasien.GolonganDarah != "" {
		golDarah = *pasien.GolonganDarah
	}
	riwayatAlergi := "Tidak ada alergi yang dilaporkan"
	if pasien.RiwayatAlergi != nil && *pasien.RiwayatAlergi != "" {
		riwayatAlergi = *pasien.RiwayatAlergi
	}

	resp := dto.KartuDigitalResponse{
		ID:             pasien.ID,
		NoRM:           noRM,
		NamaLengkap:    pasien.NamaLengkap,
		NIK:            nik,
		TanggalLahir:   pasien.TanggalLahir.Format("2006-01-02"),
		Umur:           pasien.Umur,
		JenisKelamin:   pasien.JenisKelamin,
		GolonganDarah:  golDarah,
		RiwayatAlergi:  riwayatAlergi,
		Alamat:         alamat,
		NoWa:           pasien.NoWa,
		KategoriPasien: pasien.KategoriPasien,
		TanggalDaftar:  pasien.CreatedAt.Format("2006-01-02"),
		NamaKlinik:     namaKlinik,
		AlamatKlinik:   alamatKlinik,
		BarcodeData:    noRM,
		QRCodeData:     fmt.Sprintf("INDAHCARE:%s:%s", noRM, pasien.NamaLengkap),
	}

	utils.SuccessResponse(c, "Berhasil", resp)
}

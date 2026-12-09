package handlers

import (
	"database/sql"
	"strings"
	"time"

	"ic-plus-backend/dto"
	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type BidanHandler struct {
	pasienRepo     repositories.PasienRepo
	userRepo       repositories.UserRepo
	bidanRepo      repositories.BidanRepo
	pengaturanRepo repositories.PengaturanRepo
	db             *sql.DB
	validate       *validator.Validate
}

func NewBidanHandler(pasienRepo repositories.PasienRepo, userRepo repositories.UserRepo, bidanRepo repositories.BidanRepo, pengaturanRepo repositories.PengaturanRepo, db *sql.DB) *BidanHandler {
	return &BidanHandler{
		pasienRepo:     pasienRepo,
		userRepo:       userRepo,
		bidanRepo:      bidanRepo,
		pengaturanRepo: pengaturanRepo,
		db:             db,
		validate:       validator.New(),
	}
}

func (h *BidanHandler) GetAllPasien(c *gin.Context) {
	search := strings.TrimSpace(c.DefaultQuery("search", ""))
	p := utils.GetPaginationParams(c)

	patients, total, err := h.pasienRepo.FindAll(c.Request.Context(), search, p.Limit, p.Offset)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil data pasien")
		return
	}
	utils.PaginatedResponse(c, "Berhasil", patients, utils.BuildMeta(total, p))
}

func (h *BidanHandler) GetPasienByID(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 { return }

	pasien, err := h.pasienRepo.FindByID(c.Request.Context(), id)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Pasien tidak ditemukan")
		return
	}
	utils.SuccessResponse(c, "Berhasil", pasien)
}

func (h *BidanHandler) CreatePasien(c *gin.Context) {
	var req dto.CreatePasienByBidanRequest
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

	tglLahir, err := time.Parse("2006-01-02", req.TanggalLahir)
	if err != nil {
		utils.BadRequest(c, "Format tanggal lahir tidak valid")
		return
	}
	if tglLahir.After(time.Now()) {
		utils.BadRequest(c, "Tanggal lahir tidak boleh di masa depan")
		return
	}

	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		utils.InternalError(c, "Gagal memulai transaksi")
		return
	}
	defer tx.Rollback()

	dummyEmail := req.NoWa + "@ic-plus.local"
	dummyHash := "$2a$12$placeholder"

	user, err := h.userRepo.CreateTx(c.Request.Context(), tx, dummyEmail, dummyHash, "pasien")
	if err != nil {
		utils.InternalError(c, "Gagal membuat akun pasien")
		return
	}

	var golDarah *string
	if req.GolonganDarah != "" { golDarah = &req.GolonganDarah }

	jk := strings.ToLower(req.JenisKelamin)
	if jk != "laki-laki" {
		jk = "perempuan"
	}

	pasien, err := h.pasienRepo.CreateByBidan(c.Request.Context(), tx, req.NamaLengkap, tglLahir, jk, req.Alamat, req.NoWa, golDarah, user.ID)
	if err != nil {
		utils.InternalError(c, "Gagal menyimpan data pasien")
		return
	}

	if req.NIK != "" || req.KategoriPasien != "" || req.RiwayatAlergi != "" {
		var nikVal *string
		if req.NIK != "" { nikVal = &req.NIK }
		var katVal *string
		if req.KategoriPasien != "" { katVal = &req.KategoriPasien }
		var alergiVal *string
		if req.RiwayatAlergi != "" { alergiVal = &req.RiwayatAlergi }
		if err := h.pasienRepo.UpdateDetailTx(c.Request.Context(), tx, pasien.ID, pasien.NamaLengkap, pasien.TanggalLahir, jk, req.Alamat, req.NoWa, golDarah, nikVal, katVal, alergiVal); err != nil {
			utils.InternalError(c, "Gagal menyimpan detail pasien")
			return
		}
	}

	if req.KontakDaruratNama != "" || req.KontakDaruratHp != "" || req.NamaSuami != "" {
		var kdNama, kdHp, suami *string
		if req.KontakDaruratNama != "" { kdNama = &req.KontakDaruratNama }
		if req.KontakDaruratHp != "" { kdHp = &req.KontakDaruratHp }
		if req.NamaSuami != "" { suami = &req.NamaSuami }
		if err := h.pasienRepo.UpdateExtendedProfileTx(c.Request.Context(), tx, pasien.ID, kdNama, kdHp, suami); err != nil {
			utils.InternalError(c, "Gagal menyimpan profil tambahan pasien")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		utils.InternalError(c, "Gagal menyimpan")
		return
	}

	updatedPasien, _ := h.pasienRepo.FindByID(c.Request.Context(), pasien.ID)
	if updatedPasien != nil {
		pasien = updatedPasien
	}

	utils.CreatedResponse(c, "Pasien berhasil ditambahkan", pasien)
}

func (h *BidanHandler) UpdatePasien(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 { return }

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

	pasien, err := h.pasienRepo.FindByID(c.Request.Context(), id)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Pasien tidak ditemukan")
		return
	}

	nama := pasien.NamaLengkap
	if req.NamaLengkap != "" { nama = req.NamaLengkap }
	tglLahir := pasien.TanggalLahir
	if req.TanggalLahir != "" {
		t, parseErr := time.Parse("2006-01-02", req.TanggalLahir)
		if parseErr != nil {
			utils.BadRequest(c, "Format tanggal lahir tidak valid (gunakan YYYY-MM-DD)")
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
		jk = strings.ToLower(req.JenisKelamin)
		if jk != "laki-laki" {
			jk = "perempuan"
		}
	}
	alamat := ""
	if pasien.Alamat != nil { alamat = *pasien.Alamat }
	if req.Alamat != "" { alamat = req.Alamat }
	noWa := pasien.NoWa
	if req.NoWa != "" { noWa = req.NoWa }
	golDarah := pasien.GolonganDarah
	if req.GolonganDarah != "" { golDarah = &req.GolonganDarah }

	var nikVal *string
	if req.NIK != "" {
		nikVal = &req.NIK
	} else {
		nikVal = pasien.NIK
	}

	var katVal *string
	if req.KategoriPasien != "" {
		katVal = &req.KategoriPasien
	}

	var alergiVal *string
	if req.RiwayatAlergi != "" {
		alergiVal = &req.RiwayatAlergi
	} else {
		alergiVal = pasien.RiwayatAlergi
	}

	err = h.pasienRepo.UpdateDetail(c.Request.Context(), id, nama, tglLahir, jk, alamat, noWa, golDarah, nikVal, katVal, alergiVal)
	if err != nil {
		utils.InternalError(c, "Gagal memperbarui pasien: "+err.Error())
		return
	}
	if req.KontakDaruratNama != "" || req.KontakDaruratHp != "" || req.NamaSuami != "" {
		var kdNama, kdHp, suami *string
		if req.KontakDaruratNama != "" { kdNama = &req.KontakDaruratNama }
		if req.KontakDaruratHp != "" { kdHp = &req.KontakDaruratHp }
		if req.NamaSuami != "" { suami = &req.NamaSuami }
		_ = h.pasienRepo.UpdateExtendedProfile(c.Request.Context(), id, kdNama, kdHp, suami)
	}
	updatedPasien, _ := h.pasienRepo.FindByID(c.Request.Context(), id)
	utils.SuccessResponse(c, "Pasien berhasil diperbarui", updatedPasien)
}

// GetProfile returns the authenticated midwife's full professional profile.
func (h *BidanHandler) GetProfile(c *gin.Context) {
	userID := c.GetInt("user_id")
	profile, err := h.bidanRepo.GetProfileByUserID(c.Request.Context(), userID)
	if err != nil || profile == nil {
		utils.NotFound(c, "Profil bidan tidak ditemukan")
		return
	}
	utils.SuccessResponse(c, "Berhasil", profile)
}

// UpdateProfile updates the authenticated midwife's profile details.
func (h *BidanHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetInt("user_id")
	existing, err := h.bidanRepo.GetProfileByUserID(c.Request.Context(), userID)
	if err != nil || existing == nil {
		utils.NotFound(c, "Profil bidan tidak ditemukan")
		return
	}

	var req struct {
		NamaLengkap      string `json:"nama_lengkap"`
		Nama             string `json:"nama"`
		NIK              string `json:"nik"`
		NoSTR            string `json:"no_str"`
		STRB             string `json:"strb"`
		SIPB             string `json:"sipb"`
		NoIBI            string `json:"no_ibi"`
		NoIBICamel       string `json:"noIbi"`
		FaskesCode       string `json:"faskes_code"`
		FaskesCodeCamel  string `json:"faskesCode"`
		Pendidikan       string `json:"pendidikan"`
		Institusi        string `json:"institusi"`
		TahunLulus       string `json:"tahun_lulus"`
		TahunLulusCamel  string `json:"tahunLulus"`
		PengalamanTahun  string `json:"pengalaman_tahun"`
		PengalamanCamel  string `json:"pengalamanTahun"`
		Spesialisasi     string `json:"spesialisasi"`
		NoWa             string `json:"no_wa"`
		Telepon          string `json:"telepon"`
		NoTeleponDarurat string `json:"no_telepon_darurat"`
		TeleponDarurat   string `json:"teleponDarurat"`
		AlamatPraktik    string `json:"alamat_praktik"`
		AlamatPraktikCml string `json:"alamatPraktik"`
		Kota             string `json:"kota"`
		JamOperasional   string `json:"jam_operasional"`
		JamOpCamel       string `json:"jamOperasional"`
		Bio              string `json:"bio"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data profil bidan tidak valid")
		return
	}

	pickPtr := func(cur *string, candidates ...string) *string {
		for _, v := range candidates {
			trimmed := strings.TrimSpace(v)
			if trimmed != "" {
				return &trimmed
			}
		}
		return cur
	}

	nama := existing.NamaLengkap
	if trimmedNama := strings.TrimSpace(req.NamaLengkap); trimmedNama != "" {
		nama = trimmedNama
	} else if trimmedAlt := strings.TrimSpace(req.Nama); trimmedAlt != "" {
		nama = trimmedAlt
	}
	if strings.TrimSpace(nama) == "" {
		utils.BadRequest(c, "Nama lengkap bidan tidak boleh kosong")
		return
	}

	updated := models.Bidan{
		NamaLengkap:      nama,
		NIK:              pickPtr(existing.NIK, req.NIK),
		NoSTR:            pickPtr(existing.NoSTR, req.NoSTR, req.STRB),
		SIPB:             pickPtr(existing.SIPB, req.SIPB),
		NoIBI:            pickPtr(existing.NoIBI, req.NoIBI, req.NoIBICamel),
		FaskesCode:       pickPtr(existing.FaskesCode, req.FaskesCode, req.FaskesCodeCamel),
		Pendidikan:       pickPtr(existing.Pendidikan, req.Pendidikan),
		Institusi:        pickPtr(existing.Institusi, req.Institusi),
		TahunLulus:       pickPtr(existing.TahunLulus, req.TahunLulus, req.TahunLulusCamel),
		PengalamanTahun:  pickPtr(existing.PengalamanTahun, req.PengalamanTahun, req.PengalamanCamel),
		Spesialisasi:     pickPtr(existing.Spesialisasi, req.Spesialisasi),
		NoWa:             pickPtr(existing.NoWa, req.NoWa, req.Telepon),
		NoTeleponDarurat: pickPtr(existing.NoTeleponDarurat, req.NoTeleponDarurat, req.TeleponDarurat),
		AlamatPraktik:    pickPtr(existing.AlamatPraktik, req.AlamatPraktik, req.AlamatPraktikCml),
		Kota:             pickPtr(existing.Kota, req.Kota),
		JamOperasional:   pickPtr(existing.JamOperasional, req.JamOperasional, req.JamOpCamel),
		Bio:              pickPtr(existing.Bio, req.Bio),
	}

	if err := h.bidanRepo.UpdateProfileByUserID(c.Request.Context(), userID, updated); err != nil {
		utils.InternalError(c, "Gagal memperbarui profil bidan: "+err.Error())
		return
	}
	refreshed, _ := h.bidanRepo.GetProfileByUserID(c.Request.Context(), userID)
	utils.SuccessResponse(c, "Profil bidan berhasil diperbarui", refreshed)
}

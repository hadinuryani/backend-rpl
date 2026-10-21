package handlers

import (
	"database/sql"
	"fmt"
	"time"

	"ic-plus-backend/dto"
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
	search := c.DefaultQuery("search", "")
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
	if err := h.validate.Struct(req); err != nil {
		utils.ValidationErrorResponse(c, "Validasi gagal", err.Error())
		return
	}

	tglLahir, err := time.Parse("2006-01-02", req.TanggalLahir)
	if err != nil {
		utils.BadRequest(c, "Format tanggal lahir tidak valid")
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

	pasien, err := h.pasienRepo.CreateByBidan(c.Request.Context(), tx, req.NamaLengkap, tglLahir, req.JenisKelamin, req.Alamat, req.NoWa, golDarah, user.ID)
	if err != nil {
		utils.InternalError(c, "Gagal menyimpan data pasien")
		return
	}

	if req.NIK != "" || req.KategoriPasien != "" {
		var nikVal *string
		if req.NIK != "" { nikVal = &req.NIK }
		var katVal *string
		if req.KategoriPasien != "" { katVal = &req.KategoriPasien }
		var alergiVal *string
		if req.RiwayatAlergi != "" { alergiVal = &req.RiwayatAlergi }
		_ = h.pasienRepo.UpdateDetail(c.Request.Context(), pasien.ID, pasien.NamaLengkap, pasien.TanggalLahir, pasien.JenisKelamin, req.Alamat, req.NoWa, golDarah, nikVal, katVal, alergiVal)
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

	pasien, err := h.pasienRepo.FindByID(c.Request.Context(), id)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Pasien tidak ditemukan")
		return
	}

	nama := pasien.NamaLengkap
	if req.NamaLengkap != "" { nama = req.NamaLengkap }
	tglLahir := pasien.TanggalLahir
	if req.TanggalLahir != "" {
		t, _ := time.Parse("2006-01-02", req.TanggalLahir)
		tglLahir = t
	}
	jk := pasien.JenisKelamin
	if req.JenisKelamin != "" { jk = req.JenisKelamin }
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
	utils.SuccessResponse(c, "Pasien berhasil diperbarui", nil)
}

// GetKartuDigitalByPasienID returns digital patient ID card info for a specific patient (bidan).
func (h *BidanHandler) GetKartuDigitalByPasienID(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 { return }

	pasien, err := h.pasienRepo.FindByID(c.Request.Context(), id)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Pasien tidak ditemukan")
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

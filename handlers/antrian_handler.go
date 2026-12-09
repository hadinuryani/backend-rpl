package handlers

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ic-plus-backend/dto"
	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
	"ic-plus-backend/services"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type AntrianHandler struct {
	service        *services.AntrianService
	repo           repositories.AntrianRepo
	pasienRepo     repositories.PasienRepo
	userRepo       repositories.UserRepo
	pengaturanRepo repositories.PengaturanRepo
	klinikRepo     repositories.KlinikRepo
	db             *sql.DB
	validate       *validator.Validate
}

func NewAntrianHandler(service *services.AntrianService, repo repositories.AntrianRepo, pasienRepo repositories.PasienRepo, pengaturanRepo repositories.PengaturanRepo, klinikRepo repositories.KlinikRepo, userRepo repositories.UserRepo, db *sql.DB) *AntrianHandler {
	return &AntrianHandler{
		service:        service,
		repo:           repo,
		pasienRepo:     pasienRepo,
		userRepo:       userRepo,
		pengaturanRepo: pengaturanRepo,
		klinikRepo:     klinikRepo,
		db:             db,
		validate:       validator.New(),
	}
}

// CreateAntrian handles patient visit registration online from patient portal.
func (h *AntrianHandler) CreateAntrian(c *gin.Context) {
	userID := c.GetInt("user_id")
	pasien, err := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Profil pasien tidak ditemukan")
		return
	}

	var req dto.CreateAntrianRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid")
		return
	}
	utils.TrimStrings(
		&req.TanggalKunjungan, &req.Keluhan, &req.LayananNama,
		&req.LayananID, &req.JamJanji, &req.CatatanPasien, &req.PrioritasAlasan,
	)
	if err := h.validate.Struct(req); err != nil {
		utils.ValidationErrorResponse(c, "Validasi gagal", err.Error())
		return
	}

	antrian, err := h.service.CreateAntrian(c.Request.Context(), pasien.ID, req.TanggalKunjungan, req.Keluhan, req.IsCito, req.PrioritasAlasan)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	loc, _ := time.LoadLocation("Asia/Jakarta")
	if loc == nil {
		loc = time.Local
	}
	noReg := fmt.Sprintf("REG-%d-%04d", time.Now().In(loc).Year(), antrian.ID)
	if err := h.repo.UpdateVisitMeta(c.Request.Context(), antrian.ID, noReg, req.LayananNama, req.LayananID, req.JamJanji, "", "Belum Datang", req.CatatanPasien); err != nil {
		utils.InternalError(c, "Gagal menyimpan metadata kunjungan: "+err.Error())
		return
	}
	if full, findErr := h.repo.FindByID(c.Request.Context(), antrian.ID); findErr == nil && full != nil {
		antrian = full
	}

	utils.CreatedResponse(c, "Pendaftaran berhasil", antrian)
}

// CreateWalkInAntrian registers a patient visit directly at the clinic front desk / receptionist.
func (h *AntrianHandler) CreateWalkInAntrian(c *gin.Context) {
	var req dto.CreateWalkInAntrianRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid")
		return
	}
	utils.TrimStrings(
		&req.NamaLengkap, &req.NIK, &req.TanggalLahir, &req.JenisKelamin,
		&req.Alamat, &req.NoWa, &req.GolonganDarah, &req.KategoriPasien,
		&req.RiwayatAlergi, &req.TanggalKunjungan, &req.Keluhan,
		&req.LayananNama, &req.LayananID, &req.JamJanji, &req.PrioritasAlasan,
	)
	req.KategoriPasien = strings.ToLower(req.KategoriPasien)
	if err := h.validate.Struct(req); err != nil {
		utils.ValidationErrorResponse(c, "Validasi gagal", err.Error())
		return
	}

	clinicStatus := h.klinikRepo.GetStatusString(c.Request.Context())
	if clinicStatus == "tutup" && !req.IsCito {
		utils.BadRequest(c, "Klinik sedang tutup. Pendaftaran antrian non-darurat tidak dapat diproses saat klinik tutup.")
		return
	}

	tanggalKunjungan := req.TanggalKunjungan
	if tanggalKunjungan == "" {
		tanggalKunjungan = time.Now().Format("2006-01-02")
	} else {
		parsedVisit, err := time.Parse("2006-01-02", tanggalKunjungan)
		if err != nil {
			utils.BadRequest(c, "Format tanggal kunjungan tidak valid (gunakan YYYY-MM-DD)")
			return
		}
		today := time.Now().Truncate(24 * time.Hour)
		if parsedVisit.Before(today) {
			utils.BadRequest(c, "Tanggal kunjungan tidak boleh di masa lampau")
			return
		}
	}

	var targetPasienID int
	var createdUserID int

	// Case 1: Existing registered patient selected
	if req.PasienID != nil && *req.PasienID > 0 {
		p, err := h.pasienRepo.FindByID(c.Request.Context(), *req.PasienID)
		if err != nil || p == nil {
			utils.NotFound(c, "Data pasien tidak ditemukan")
			return
		}
		targetPasienID = p.ID
	} else {
		// Case 2: New Walk-In patient registered on the spot
		if req.NamaLengkap == "" {
			utils.BadRequest(c, "Nama lengkap pasien wajib diisi untuk pasien baru")
			return
		}

		if req.NIK != "" && len(req.NIK) != 16 {
			utils.BadRequest(c, "NIK harus berupa 16 digit angka")
			return
		}

		tglLahir := time.Now().AddDate(-25, 0, 0)
		if req.TanggalLahir != "" {
			parsed, parseErr := time.Parse("2006-01-02", req.TanggalLahir)
			if parseErr != nil {
				utils.BadRequest(c, "Format tanggal lahir tidak valid (gunakan YYYY-MM-DD)")
				return
			}
			if parsed.After(time.Now()) {
				utils.BadRequest(c, "Tanggal lahir tidak boleh di masa depan")
				return
			}
			tglLahir = parsed
		}

		rawJk := strings.ToLower(req.JenisKelamin)
		jk := "perempuan"
		if rawJk == "l" || rawJk == "pria" || rawJk == "male" || rawJk == "laki-laki" {
			jk = "laki-laki"
		}

		noWa := req.NoWa
		if noWa == "" {
			noWa = "-"
		}

		if h.db == nil || h.userRepo == nil {
			utils.InternalError(c, "Konfigurasi database server walk-in belum lengkap")
			return
		}

		tx, err := h.db.BeginTx(c.Request.Context(), nil)
		if err != nil {
			utils.InternalError(c, "Gagal memulai transaksi registrasi")
			return
		}
		defer tx.Rollback()

		dummyEmail := fmt.Sprintf("walkin_%d_%d@ic-plus.local", time.Now().Unix(), time.Now().UnixNano()%100000)
		dummyHash := "$2a$12$placeholder"

		user, err := h.userRepo.CreateTx(c.Request.Context(), tx, dummyEmail, dummyHash, "pasien")
		if err != nil {
			utils.InternalError(c, "Gagal membuat akun internal pasien")
			return
		}

		var golDarah *string
		if req.GolonganDarah != "" {
			golDarah = &req.GolonganDarah
		}

		newPasien, err := h.pasienRepo.CreateByBidan(c.Request.Context(), tx, req.NamaLengkap, tglLahir, jk, req.Alamat, noWa, golDarah, user.ID)
		if err != nil {
			utils.InternalError(c, "Gagal menyimpan data pasien baru: "+err.Error())
			return
		}

		// Update NIK, Kategori, and Riwayat Alergi within the same transaction
		var nikVal *string
		if req.NIK != "" { nikVal = &req.NIK }
		katVal := "umum"
		if req.KategoriPasien != "" { katVal = req.KategoriPasien }
		alergiVal := "Tidak ada"
		if req.RiwayatAlergi != "" { alergiVal = req.RiwayatAlergi }

		_, err = tx.ExecContext(c.Request.Context(),
			`UPDATE pasien SET nik = ?, kategori_pasien = COALESCE(?, 'umum'), riwayat_alergi = COALESCE(?, 'Tidak ada') WHERE id = ?`,
			nikVal, katVal, alergiVal, newPasien.ID,
		)
		if err != nil {
			utils.InternalError(c, "Gagal melengkapi data pasien: "+err.Error())
			return
		}

		if err := tx.Commit(); err != nil {
			utils.InternalError(c, "Gagal menyimpan pendaftaran pasien")
			return
		}

		targetPasienID = newPasien.ID
		createdUserID = user.ID
	}

	// Create Queue Ticket
	antrian, err := h.service.CreateAntrian(c.Request.Context(), targetPasienID, tanggalKunjungan, req.Keluhan, req.IsCito, req.PrioritasAlasan)
	if err != nil {
		if createdUserID > 0 && h.db != nil {
			_, _ = h.db.ExecContext(c.Request.Context(), `DELETE FROM users WHERE id = ?`, createdUserID)
		}
		utils.BadRequest(c, err.Error())
		return
	}

	loc, _ := time.LoadLocation("Asia/Jakarta")
	if loc == nil {
		loc = time.Local
	}
	nowWIB := time.Now().In(loc)
	noReg := fmt.Sprintf("REG-%d-%04d", nowWIB.Year(), antrian.ID)
	if err := h.repo.UpdateVisitMeta(c.Request.Context(), antrian.ID, noReg, req.LayananNama, req.LayananID, req.JamJanji, nowWIB.Format("15:04")+" WIB", "Sudah Hadir", ""); err != nil {
		utils.InternalError(c, "Gagal memperbarui metadata kunjungan: "+err.Error())
		return
	}

	// Re-fetch antrian with joined patient details for complete ticket printout
	antrianDetail, err := h.repo.FindByID(c.Request.Context(), antrian.ID)
	if err == nil && antrianDetail != nil {
		antrian = antrianDetail
	}

	utils.CreatedResponse(c, "Pendaftaran walk-in berhasil, tiket antrian diterbitkan", antrian)
}

// GetMyAntrian returns the logged-in patient's antrian history.
func (h *AntrianHandler) GetMyAntrian(c *gin.Context) {
	userID := c.GetInt("user_id")
	pasien, _ := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
	if pasien == nil {
		utils.NotFound(c, "Profil pasien tidak ditemukan")
		return
	}
	p := utils.GetPaginationParams(c)
	list, total, err := h.repo.FindByPasienID(c.Request.Context(), pasien.ID, p.Limit, p.Offset)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil data antrian")
		return
	}
	utils.PaginatedResponse(c, "Berhasil", list, utils.BuildMeta(total, p))
}

// GetAntrianDetail returns a single antrian detail.
func (h *AntrianHandler) GetAntrianDetail(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 { return }

	antrian, err := h.repo.FindByID(c.Request.Context(), id)
	if err != nil || antrian == nil {
		utils.NotFound(c, "Antrian tidak ditemukan")
		return
	}

	// IDOR protection: pasien can only view their own antrian
	role := c.GetString("role")
	if role == "pasien" {
		userID := c.GetInt("user_id")
		pasien, err := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
		if err != nil || pasien == nil || pasien.ID != antrian.PasienID {
			utils.Forbidden(c, "Anda tidak memiliki izin untuk melihat antrian ini")
			return
		}
	}

	utils.SuccessResponse(c, "Berhasil", antrian)
}

// GetTodayAntrian returns today's queue list or all queues (?all=1 / ?tanggal=all) for bidan.
func (h *AntrianHandler) GetTodayAntrian(c *gin.Context) {
	status := strings.TrimSpace(c.DefaultQuery("status", ""))
	search := strings.TrimSpace(c.DefaultQuery("search", ""))
	p := utils.GetPaginationParams(c)

	if c.Query("all") == "1" || c.Query("tanggal") == "all" {
		list, total, err := h.repo.FindAllBidan(c.Request.Context(), status, search, p.Limit, p.Offset)
		if err != nil {
			utils.InternalError(c, "Gagal mengambil data semua kunjungan")
			return
		}
		utils.PaginatedResponse(c, "Berhasil", list, utils.BuildMeta(total, p))
		return
	}

	loc, _ := time.LoadLocation("Asia/Jakarta")
	if loc == nil {
		loc = time.Local
	}
	tanggalStr := c.DefaultQuery("tanggal", time.Now().In(loc).Format("2006-01-02"))

	list, total, err := h.repo.FindByDateAndStatus(c.Request.Context(), tanggalStr, status, p.Limit, p.Offset)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil data antrian")
		return
	}
	utils.PaginatedResponse(c, "Berhasil", list, utils.BuildMeta(total, p))
}

// UpdateStatus updates queue workflow status, attendance status, and midwife notes.
func (h *AntrianHandler) UpdateStatus(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 {
		return
	}

	var req struct {
		Status           string `json:"status"`
		StatusKedatangan string `json:"status_kedatangan"`
		CatatanBidan     string `json:"catatan_bidan"`
		JamHadir         string `json:"jam_hadir"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data status tidak valid")
		return
	}
	utils.TrimStrings(&req.Status, &req.StatusKedatangan, &req.CatatanBidan, &req.JamHadir)
	req.Status = strings.ToLower(req.Status)
	if req.Status == "" && req.StatusKedatangan == "" && req.JamHadir == "" && req.CatatanBidan == "" {
		utils.BadRequest(c, "Minimal satu field status harus diisi")
		return
	}

	ctx := c.Request.Context()
	if req.Status != "" {
		validStatuses := map[string]bool{"menunggu": true, "proses": true, "selesai": true, "batal": true}
		if !validStatuses[req.Status] {
			utils.BadRequest(c, "Status antrian tidak valid")
			return
		}
		if err := h.repo.UpdateStatusWithNote(ctx, id, req.Status, req.CatatanBidan); err != nil {
			utils.InternalError(c, "Gagal memperbarui status antrian: "+err.Error())
			return
		}
		if req.Status == "selesai" && h.db != nil {
			loc, _ := time.LoadLocation("Asia/Jakarta")
			if loc == nil { loc = time.Local }
			_, _ = h.db.ExecContext(ctx, `UPDATE antrian SET waktu_selesai = COALESCE(waktu_selesai, ?) WHERE id = ?`, time.Now().In(loc).Format("15:04")+" WIB", id)
		}
	}

	if (req.StatusKedatangan != "" || req.JamHadir != "") && h.db != nil {
		_, _ = h.db.ExecContext(ctx,
			`UPDATE antrian SET status_kedatangan = COALESCE(NULLIF(?, ''), status_kedatangan), jam_hadir = COALESCE(NULLIF(?, ''), jam_hadir) WHERE id = ?`,
			req.StatusKedatangan, req.JamHadir, id,
		)
	}

	updated, _ := h.repo.FindByID(ctx, id)
	utils.SuccessResponse(c, "Status kunjungan diperbarui", updated)
}

// CancelAntrian cancels an antrian (bidan) with optional reason.
func (h *AntrianHandler) CancelAntrian(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 {
		return
	}

	var req struct {
		AlasanBatal string `json:"alasan_batal"`
	}
	_ = c.ShouldBindJSON(&req)
	alasan := strings.TrimSpace(req.AlasanBatal)
	if alasan == "" {
		alasan = "Dibatalkan oleh Bidan"
	}

	if err := h.repo.CancelWithReason(c.Request.Context(), id, alasan, "Bidan"); err != nil {
		utils.InternalError(c, "Gagal membatalkan antrian")
		return
	}
	utils.SuccessResponse(c, "Antrian berhasil dibatalkan", nil)
}

// CancelByPasien allows a patient to cancel their own waiting appointment.
func (h *AntrianHandler) CancelByPasien(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 {
		return
	}

	userID := c.GetInt("user_id")
	pasien, err := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Profil pasien tidak ditemukan")
		return
	}

	antrian, err := h.repo.FindByID(c.Request.Context(), id)
	if err != nil || antrian == nil {
		utils.NotFound(c, "Kunjungan tidak ditemukan")
		return
	}
	if antrian.PasienID != pasien.ID {
		utils.Forbidden(c, "Anda tidak memiliki izin membatalkan kunjungan ini")
		return
	}
	if antrian.Status == "selesai" || antrian.Status == "proses" {
		utils.BadRequest(c, "Kunjungan yang sedang diproses atau selesai tidak dapat dibatalkan")
		return
	}

	var req struct {
		AlasanBatal string `json:"alasan_batal"`
	}
	_ = c.ShouldBindJSON(&req)
	alasan := strings.TrimSpace(req.AlasanBatal)
	if alasan == "" {
		alasan = "Dibatalkan oleh Pasien"
	}

	if err := h.repo.CancelWithReason(c.Request.Context(), id, alasan, "Pasien"); err != nil {
		utils.InternalError(c, "Gagal membatalkan kunjungan")
		return
	}
	utils.SuccessResponse(c, "Pendaftaran kunjungan berhasil dibatalkan", nil)
}

// PanggilAntrian triggers audio/screen call for a patient queue number (bidan).
func (h *AntrianHandler) PanggilAntrian(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 { return }

	var req dto.PanggilAntrianRequest
	_ = c.ShouldBindJSON(&req)
	utils.TrimStrings(&req.RuangPanggil)

	ruang := req.RuangPanggil
	if ruang == "" && h.pengaturanRepo != nil {
		if val, err := h.pengaturanRepo.GetByKey(c.Request.Context(), "suara_loket_nama"); err == nil && val != "" {
			ruang = val
		}
	}
	if ruang == "" {
		ruang = "Ruang Periksa Bidan"
	}

	antrian, err := h.repo.Panggil(c.Request.Context(), id, ruang)
	if err != nil {
		utils.InternalError(c, "Gagal memanggil antrian: "+err.Error())
		return
	}

	utils.SuccessResponse(c, "Antrian berhasil dipanggil", antrian)
}

// GetDisplayAntrian returns real-time waiting room TV display data (public, no auth required).
func (h *AntrianHandler) GetDisplayAntrian(c *gin.Context) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)
	tanggalStr := c.DefaultQuery("tanggal", now.Format("2006-01-02"))

	klinikStatus := "buka"
	if h.klinikRepo != nil {
		klinikStatus = h.klinikRepo.GetStatusString(c.Request.Context())
	}

	namaKlinik := "Klinik Indah Care Plus"
	alamatKlinik := "Jl. Indah Care No. 45, Jakarta"
	runningText := "Selamat Datang di Praktik Mandiri Bidan & Klinik Indah Care Plus. Mengutamakan Pelayanan Ramah, Nyaman & Berstandar Kemenkes RI."
	suaraAktif := true

	if h.pengaturanRepo != nil {
		if val, err := h.pengaturanRepo.GetByKey(c.Request.Context(), "nama_klinik"); err == nil && val != "" {
			namaKlinik = val
		}
		if val, err := h.pengaturanRepo.GetByKey(c.Request.Context(), "alamat_klinik"); err == nil && val != "" {
			alamatKlinik = val
		}
		if val, err := h.pengaturanRepo.GetByKey(c.Request.Context(), "running_text_antrian"); err == nil && val != "" {
			runningText = val
		}
		if val, err := h.pengaturanRepo.GetByKey(c.Request.Context(), "suara_aktif"); err == nil && val == "false" {
			suaraAktif = false
		}
	}

	currentCalled, upcoming, total, waiting, done, err := h.repo.GetDisplayData(c.Request.Context(), tanggalStr)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil data display antrian: "+err.Error())
		return
	}

	if upcoming == nil {
		upcoming = []models.Antrian{}
	}

	resp := dto.DisplayAntrianResponse{
		StatusKlinik:    klinikStatus,
		NamaKlinik:      namaKlinik,
		AlamatKlinik:    alamatKlinik,
		RunningText:     runningText,
		SuaraAktif:      suaraAktif,
		ServerTime:      now.Format("15:04:05"),
		CurrentCalled:   currentCalled,
		UpcomingWaiting: upcoming,
		Stats: dto.DisplayAntrianStats{
			TotalHariIni: total,
			Menunggu:     waiting,
			Selesai:      done,
		},
	}

	utils.SuccessResponse(c, "Berhasil", resp)
}

// parseID extracts and validates an integer ID from URL params.
func parseID(c *gin.Context, param string) int {
	idStr := c.Param(param)
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		utils.BadRequest(c, "ID tidak valid")
		return 0
	}
	return id
}

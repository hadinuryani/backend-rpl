package handlers

import (
	"database/sql"
	"fmt"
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

type InventoriHandler struct {
	service         *services.InventoriService
	repo            repositories.InventoriRepo
	bidanRepo       repositories.BidanRepo
	pengeluaranRepo repositories.PengeluaranRepo
	db              *sql.DB
	validate        *validator.Validate
}

func NewInventoriHandler(
	svc *services.InventoriService,
	repo repositories.InventoriRepo,
	bidanRepo repositories.BidanRepo,
	pengeluaranRepo repositories.PengeluaranRepo,
	db ...*sql.DB,
) *InventoriHandler {
	var database *sql.DB
	if len(db) > 0 {
		database = db[0]
	}
	return &InventoriHandler{
		service:         svc,
		repo:            repo,
		bidanRepo:       bidanRepo,
		pengeluaranRepo: pengeluaranRepo,
		db:              database,
		validate:        validator.New(),
	}
}

func (h *InventoriHandler) GetAllObat(c *gin.Context) {
	search := strings.TrimSpace(c.Query("search"))
	status := strings.TrimSpace(c.Query("status"))
	p := utils.GetPaginationParams(c)
	list, total, err := h.repo.FindAllObat(c.Request.Context(), search, status, p.Limit, p.Offset)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil data")
		return
	}
	utils.PaginatedResponse(c, "Berhasil", list, utils.BuildMeta(total, p))
}

func (h *InventoriHandler) CreateObat(c *gin.Context) {
	var req dto.CreateObatWithInventoriRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid")
		return
	}
	utils.TrimStrings(
		&req.KodeObat, &req.NamaObat, &req.Kategori, &req.Satuan,
		&req.SuhuSimpan, &req.TanggalKadaluarsa, &req.BatchNumber,
	)
	if err := h.validate.Struct(req); err != nil {
		utils.ValidationErrorResponse(c, "Validasi gagal", err.Error())
		return
	}

	stokMin := req.BatasStokKritis
	if stokMin == 0 {
		stokMin = req.StokMinimum
	}
	if stokMin == 0 {
		stokMin = 10
	}

	var tglKadaluarsa *time.Time
	if req.TanggalKadaluarsa != "" {
		dateStr := req.TanggalKadaluarsa
		if len(dateStr) > 10 {
			dateStr = dateStr[:10]
		}
		t, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			utils.BadRequest(c, "Format tanggal kadaluarsa tidak valid")
			return
		}
		if t.Before(time.Now().Truncate(24 * time.Hour)) {
			utils.BadRequest(c, "Tanggal kadaluarsa obat baru tidak boleh hari ini atau di masa lampau")
			return
		}
		tglKadaluarsa = &t
	}
	var batch *string
	if req.BatchNumber != "" {
		batch = &req.BatchNumber
	}

	obat, err := h.repo.CreateObatWithInventori(c.Request.Context(), req.NamaObat, req.Kategori, req.Satuan, stokMin, req.JumlahStok, tglKadaluarsa, batch)
	if err != nil {
		utils.InternalError(c, "Gagal menyimpan: "+err.Error())
		return
	}

	kode := req.KodeObat
	if kode == "" {
		kode = fmt.Sprintf("OBT-%03d", obat.ID)
	}
	suhu := req.SuhuSimpan
	if suhu == "" {
		suhu = "Suhu Ruang (15-25°C)"
	}
	_ = h.repo.UpdateObatMeta(c.Request.Context(), obat.ID, &kode, &suhu, &req.HargaBeli, &req.HargaJual)
	obat.KodeObat = kode
	obat.SuhuSimpan = suhu
	obat.HargaBeli = req.HargaBeli
	obat.HargaJual = req.HargaJual
	obat.JumlahStok = req.JumlahStok
	obat.BatchNumber = batch
	obat.TanggalKadaluarsa = tglKadaluarsa

	utils.CreatedResponse(c, "Obat berhasil ditambahkan", obat)
}

func (h *InventoriHandler) UpdateObat(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 {
		return
	}
	var req dto.UpdateObatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid")
		return
	}
	utils.TrimStrings(&req.KodeObat, &req.NamaObat, &req.Kategori, &req.Satuan, &req.SuhuSimpan, &req.TanggalKadaluarsa)
	if err := h.validate.Struct(req); err != nil {
		utils.ValidationErrorResponse(c, "Validasi gagal", err.Error())
		return
	}

	stokMin := req.BatasStokKritis
	if stokMin == nil {
		stokMin = req.StokMinimum
	}

	var tglKadaluarsa *time.Time
	if req.TanggalKadaluarsa != "" {
		dateStr := req.TanggalKadaluarsa
		if len(dateStr) > 10 {
			dateStr = dateStr[:10]
		}
		t, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			utils.BadRequest(c, "Format tanggal kadaluarsa tidak valid")
			return
		}
		tglKadaluarsa = &t
	}

	if err := h.repo.UpdateObat(c.Request.Context(), id, req.NamaObat, req.Kategori, req.Satuan, stokMin, req.JumlahStok, tglKadaluarsa); err != nil {
		utils.InternalError(c, "Gagal memperbarui")
		return
	}

	var kodePtr, suhuPtr *string
	if req.KodeObat != "" {
		kodePtr = &req.KodeObat
	}
	if req.SuhuSimpan != "" {
		suhuPtr = &req.SuhuSimpan
	}
	if kodePtr != nil || suhuPtr != nil || req.HargaBeli != nil || req.HargaJual != nil {
		_ = h.repo.UpdateObatMeta(c.Request.Context(), id, kodePtr, suhuPtr, req.HargaBeli, req.HargaJual)
	}

	utils.SuccessResponse(c, "Obat berhasil diperbarui", nil)
}

func (h *InventoriHandler) DeleteObat(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 {
		return
	}
	if err := h.repo.DeleteObat(c.Request.Context(), id); err != nil {
		utils.InternalError(c, "Gagal menghapus")
		return
	}
	utils.SuccessResponse(c, "Obat berhasil dihapus", nil)
}

func (h *InventoriHandler) GetInventori(c *gin.Context) {
	statusFilter := c.DefaultQuery("status", "")
	p := utils.GetPaginationParams(c)
	list, total, err := h.repo.FindAllInventori(c.Request.Context(), statusFilter, p.Limit, p.Offset)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil data")
		return
	}
	utils.PaginatedResponse(c, "Berhasil", list, utils.BuildMeta(total, p))
}

func (h *InventoriHandler) StokMasuk(c *gin.Context) {
	userID := c.GetInt("user_id")
	bidanID, err := h.bidanRepo.FindBidanIDByUserID(c.Request.Context(), userID)
	if err != nil {
		utils.InternalError(c, "Bidan tidak ditemukan")
		return
	}

	var req struct {
		dto.StokMasukRequest
		NominalPengeluaran float64 `json:"nominal_pengeluaran"`
		NoBukti            string  `json:"no_bukti"`
		Penerima           string  `json:"penerima"`
		MetodeBayar        string  `json:"metode_bayar"`
		NamaObat           string  `json:"nama_obat"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid")
		return
	}
	utils.TrimStrings(
		&req.Keterangan, &req.TanggalKadaluarsa, &req.BatchNumber,
		&req.NoBukti, &req.Penerima, &req.MetodeBayar, &req.NamaObat,
	)
	if err := h.validate.Struct(req.StokMasukRequest); err != nil {
		utils.ValidationErrorResponse(c, "Validasi gagal", err.Error())
		return
	}
	if req.NominalPengeluaran < 0 {
		utils.BadRequest(c, "Nominal pengeluaran tidak boleh negatif")
		return
	}

	ctx := c.Request.Context()
	if h.db != nil && req.NominalPengeluaran > 0 && h.pengeluaranRepo != nil {
		var tglKadaluarsa *time.Time
		if req.TanggalKadaluarsa != "" {
			parsed, parseErr := time.Parse("2006-01-02", req.TanggalKadaluarsa)
			if parseErr != nil {
				utils.BadRequest(c, "Format tanggal kadaluarsa tidak valid")
				return
			}
			tglKadaluarsa = &parsed
		}
		var ketPtr, batchPtr *string
		if req.Keterangan != "" { ketPtr = &req.Keterangan }
		if req.BatchNumber != "" { batchPtr = &req.BatchNumber }

		tx, err := h.db.BeginTx(ctx, nil)
		if err != nil {
			utils.InternalError(c, "Gagal memulai transaksi stok masuk")
			return
		}
		defer tx.Rollback()

		if err := h.repo.StokMasukTx(ctx, tx, req.InventoriID, bidanID, req.Jumlah, ketPtr, tglKadaluarsa, batchPtr); err != nil {
			utils.BadRequest(c, err.Error())
			return
		}

		desk := req.Keterangan
		if desk == "" {
			if req.NamaObat != "" {
				desk = fmt.Sprintf("Restock %s (%d unit)", req.NamaObat, req.Jumlah)
			} else {
				desk = fmt.Sprintf("Restock stok inventori #%d (%d unit)", req.InventoriID, req.Jumlah)
			}
		}
		penerima := req.Penerima
		if penerima == "" {
			penerima = "Distributor Farmasi"
		}
		if _, err := h.pengeluaranRepo.CreateTx(ctx, tx, &models.PengeluaranKas{
			BidanID:     &bidanID,
			NoBukti:     req.NoBukti,
			Kategori:    "Pengadaan Obat & Alkes",
			KategoriKey: "pembelian_obat",
			Deskripsi:   desk,
			Penerima:    penerima,
			Nominal:     req.NominalPengeluaran,
			MetodeBayar: req.MetodeBayar,
			Petugas:     "Bidan Indah, S.Tr.Keb",
			Status:      "Lunas",
		}); err != nil {
			utils.InternalError(c, "Gagal mencatat pengeluaran restock: "+err.Error())
			return
		}

		if err := tx.Commit(); err != nil {
			utils.InternalError(c, "Gagal menyimpan transaksi restock")
			return
		}
	} else {
		if err := h.service.StokMasuk(ctx, req.InventoriID, bidanID, req.Jumlah, req.Keterangan, req.TanggalKadaluarsa, req.BatchNumber); err != nil {
			utils.BadRequest(c, err.Error())
			return
		}
	}

	utils.SuccessResponse(c, "Stok masuk berhasil dicatat", nil)
}

func (h *InventoriHandler) GetRiwayat(c *gin.Context) {
	p := utils.GetPaginationParams(c)
	list, total, err := h.repo.GetRiwayat(c.Request.Context(), p.Limit, p.Offset)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil data")
		return
	}
	utils.PaginatedResponse(c, "Berhasil", list, utils.BuildMeta(total, p))
}



package handlers

import (
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"time"

	"ic-plus-backend/dto"
	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
	"ic-plus-backend/services"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
)

type BillingHandler struct {
	billingService  *services.BillingService
	pasienRepo      repositories.PasienRepo
	pengeluaranRepo repositories.PengeluaranRepo
	emailSender     services.EmailSender
	dokuService     *services.DokuService
}

func NewBillingHandler(billingService *services.BillingService, pasienRepo repositories.PasienRepo, pengeluaranRepo repositories.PengeluaranRepo, emailSender services.EmailSender, dokuService ...*services.DokuService) *BillingHandler {
	var ds *services.DokuService
	if len(dokuService) > 0 {
		ds = dokuService[0]
	}
	return &BillingHandler{
		billingService:  billingService,
		pasienRepo:      pasienRepo,
		pengeluaranRepo: pengeluaranRepo,
		emailSender:     emailSender,
		dokuService:     ds,
	}
}

// === TARIF LAYANAN (Bidan only / Public for examination) ===

func (h *BillingHandler) GetTarifLayanan(c *gin.Context) {
	aktifOnly := c.DefaultQuery("aktif_only", "1") == "1"
	tarif, err := h.billingService.GetTarifLayanan(c.Request.Context(), aktifOnly)
	if err != nil {
		utils.InternalError(c, "Gagal memuat tarif layanan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Berhasil", tarif)
}

func (h *BillingHandler) CreateTarifLayanan(c *gin.Context) {
	var req dto.CreateTarifLayananRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid: "+err.Error())
		return
	}
	utils.TrimStrings(&req.KodeTarif, &req.NamaLayanan, &req.Kategori, &req.Deskripsi)
	if req.NamaLayanan == "" || req.Kategori == "" {
		utils.BadRequest(c, "Nama layanan dan kategori tidak boleh kosong")
		return
	}
	id, err := h.billingService.CreateTarifLayanan(c.Request.Context(), req)
	if err != nil {
		utils.InternalError(c, "Gagal menyimpan tarif layanan: "+err.Error())
		return
	}
	utils.CreatedResponse(c, "Tarif layanan berhasil ditambahkan", gin.H{"id": id})
}

func (h *BillingHandler) UpdateTarifLayanan(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		utils.BadRequest(c, "ID tidak valid")
		return
	}
	var req dto.UpdateTarifLayananRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid: "+err.Error())
		return
	}
	utils.TrimStrings(&req.NamaLayanan, &req.Kategori, &req.Deskripsi)
	if req.Biaya != nil && *req.Biaya < 0 {
		utils.BadRequest(c, "Biaya tarif layanan tidak boleh negatif")
		return
	}
	if err := h.billingService.UpdateTarifLayanan(c.Request.Context(), id, req); err != nil {
		utils.InternalError(c, "Gagal memperbarui tarif layanan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Tarif layanan berhasil diperbarui", nil)
}

func (h *BillingHandler) DeleteTarifLayanan(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "ID tidak valid")
		return
	}
	if err := h.billingService.DeleteTarifLayanan(c.Request.Context(), id); err != nil {
		utils.InternalError(c, "Gagal menonaktifkan tarif layanan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Tarif layanan berhasil dinonaktifkan", nil)
}

// === TAGIHAN / KASIR (Bidan) ===

func (h *BillingHandler) GetAllTagihan(c *gin.Context) {
	status := strings.TrimSpace(c.DefaultQuery("status", "semua"))
	search := strings.TrimSpace(c.Query("search"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	tagihanList, err := h.billingService.GetAllTagihan(c.Request.Context(), status, search, limit, offset)
	if err != nil {
		utils.InternalError(c, "Gagal memuat daftar tagihan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Berhasil", tagihanList)
}

func (h *BillingHandler) GetTagihanByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "ID tidak valid")
		return
	}
	tagihan, err := h.billingService.GetTagihanByID(c.Request.Context(), id)
	if err != nil {
		utils.InternalError(c, "Gagal memuat detail tagihan: "+err.Error())
		return
	}
	if tagihan == nil {
		utils.NotFound(c, "Tagihan tidak ditemukan")
		return
	}
	utils.SuccessResponse(c, "Berhasil", tagihan)
}

func (h *BillingHandler) BayarTagihan(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		utils.BadRequest(c, "ID tidak valid")
		return
	}
	var req dto.BayarTagihanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data pembayaran tidak valid: "+err.Error())
		return
	}
	utils.TrimStrings(&req.MetodePembayaran, &req.Catatan)
	req.MetodePembayaran = strings.ToLower(req.MetodePembayaran)
	if req.MetodePembayaran != "tunai" && req.MetodePembayaran != "qris" && req.MetodePembayaran != "transfer" {
		utils.BadRequest(c, "Metode pembayaran harus 'tunai', 'qris', atau 'transfer'")
		return
	}
	if err := h.billingService.BayarTagihan(c.Request.Context(), id, req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	updated, _ := h.billingService.GetTagihanByID(c.Request.Context(), id)
	utils.SuccessResponse(c, "Pembayaran berhasil diproses!", updated)
}

// CreateQRISPayment creates or returns an active DOKU Checkout QRIS payment for an unpaid bill.
func (h *BillingHandler) CreateQRISPayment(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		utils.BadRequest(c, "ID tagihan tidak valid")
		return
	}
	if h.dokuService == nil {
		utils.InternalError(c, "DOKU service belum diinisialisasi")
		return
	}

	ctx := c.Request.Context()
	tagihan, err := h.billingService.GetTagihanByID(ctx, id)
	if err != nil {
		utils.InternalError(c, "Gagal memuat tagihan: "+err.Error())
		return
	}
	if tagihan == nil {
		utils.NotFound(c, "Tagihan tidak ditemukan")
		return
	}
	if tagihan.StatusPembayaran == "lunas" {
		utils.BadRequest(c, "Tagihan ini sudah lunas")
		return
	}

	isLiveConfigured := h.dokuService.IsConfigured()
	if tagihan.QRISUrl != nil && *tagihan.QRISUrl != "" && tagihan.QRISExpiredAt != nil && tagihan.QRISExpiredAt.After(time.Now().Add(30*time.Second)) {
		isExistingStub := tagihan.MidtransTransactionID != nil && strings.HasPrefix(*tagihan.MidtransTransactionID, "STUB-TX-")
		if !(isLiveConfigured && isExistingStub) {
			txID := ""
			if tagihan.MidtransTransactionID != nil { txID = *tagihan.MidtransTransactionID }
			orderID := ""
			if tagihan.MidtransOrderID != nil { orderID = *tagihan.MidtransOrderID }
			qrStr := ""
			if tagihan.QRISString != nil { qrStr = *tagihan.QRISString }
			paymentURL := ""
			if strings.HasPrefix(qrStr, "http") {
				paymentURL = qrStr
			}
			utils.SuccessResponse(c, "QRIS DOKU siap dipindai", gin.H{
				"tagihan_id":     tagihan.ID,
				"order_id":       orderID,
				"transaction_id": txID,
				"payment_url":    paymentURL,
				"qris_url":       *tagihan.QRISUrl,
				"qris_string":    qrStr,
				"total_tagihan":  tagihan.TotalTagihan,
				"expired_at":     tagihan.QRISExpiredAt,
				"is_stub":        isExistingStub,
			})
			return
		}
	}

	qrisRes, err := h.dokuService.CreateQRIS(ctx, tagihan)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	if err := h.billingService.SaveQRISInfo(ctx, tagihan.ID, qrisRes.OrderID, qrisRes.TransactionID, qrisRes.QRISUrl, qrisRes.QRISString, qrisRes.ExpiredAt); err != nil {
		utils.InternalError(c, "Gagal menyimpan transaksi QRIS: "+err.Error())
		return
	}

	utils.SuccessResponse(c, "QRIS DOKU berhasil dibuat", gin.H{
		"tagihan_id":     tagihan.ID,
		"order_id":       qrisRes.OrderID,
		"transaction_id": qrisRes.TransactionID,
		"payment_url":    qrisRes.PaymentURL,
		"qris_url":       qrisRes.QRISUrl,
		"qris_string":    qrisRes.QRISString,
		"total_tagihan":  qrisRes.TotalTagihan,
		"expired_at":     qrisRes.ExpiredAt,
		"is_stub":        qrisRes.IsStub,
	})
}

// CheckQRISStatus polls local DB and DOKU Orders API for QRIS settlement status.
func (h *BillingHandler) CheckQRISStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		utils.BadRequest(c, "ID tagihan tidak valid")
		return
	}

	ctx := c.Request.Context()
	tagihan, err := h.billingService.GetTagihanByID(ctx, id)
	if err != nil {
		utils.InternalError(c, "Gagal memuat tagihan: "+err.Error())
		return
	}
	if tagihan == nil {
		utils.NotFound(c, "Tagihan tidak ditemukan")
		return
	}

	if tagihan.StatusPembayaran == "lunas" {
		utils.SuccessResponse(c, "Pembayaran QRIS telah lunas", gin.H{
			"paid":              true,
			"status_pembayaran": "lunas",
			"tagihan":           tagihan,
		})
		return
	}

	if h.dokuService != nil && h.dokuService.IsConfigured() && tagihan.MidtransOrderID != nil && *tagihan.MidtransOrderID != "" {
		st, err := h.dokuService.CheckTransactionStatus(ctx, *tagihan.MidtransOrderID)
		if err == nil && st != nil {
			if st.IsPaid {
				_ = h.billingService.BayarTagihan(ctx, tagihan.ID, dto.BayarTagihanRequest{
					MetodePembayaran: "qris",
					JumlahBayar:      tagihan.TotalTagihan,
					Catatan:          "Pembayaran QRIS DOKU (" + *tagihan.MidtransOrderID + ")",
				})
				updated, _ := h.billingService.GetTagihanByID(ctx, tagihan.ID)
				utils.SuccessResponse(c, "Pembayaran QRIS DOKU berhasil diterima!", gin.H{
					"paid":              true,
					"status_pembayaran": "lunas",
					"doku_status":       st.TransactionStatus,
					"tagihan":           updated,
				})
				return
			}
			if st.IsExpiredOrCancel {
				utils.SuccessResponse(c, "QRIS kedaluwarsa atau dibatalkan", gin.H{
					"paid":              false,
					"expired":           true,
					"status_pembayaran": tagihan.StatusPembayaran,
					"doku_status":       st.TransactionStatus,
					"tagihan":           tagihan,
				})
				return
			}
		}
	}

	utils.SuccessResponse(c, "Menunggu pembayaran QRIS", gin.H{
		"paid":              false,
		"expired":           false,
		"status_pembayaran": tagihan.StatusPembayaran,
		"tagihan":           tagihan,
	})
}

// SimulateQRISPayment settles a stub QRIS payment during development testing.
func (h *BillingHandler) SimulateQRISPayment(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		utils.BadRequest(c, "ID tagihan tidak valid")
		return
	}
	if h.dokuService != nil && h.dokuService.IsConfigured() {
		utils.BadRequest(c, "Simulasi hanya tersedia saat mode stub tanpa DOKU_CLIENT_ID / DOKU_SECRET_KEY")
		return
	}

	ctx := c.Request.Context()
	tagihan, err := h.billingService.GetTagihanByID(ctx, id)
	if err != nil || tagihan == nil {
		utils.NotFound(c, "Tagihan tidak ditemukan")
		return
	}

	if tagihan.StatusPembayaran != "lunas" {
		if err := h.billingService.BayarTagihan(ctx, id, dto.BayarTagihanRequest{
			MetodePembayaran: "qris",
			JumlahBayar:      tagihan.TotalTagihan,
			Catatan:          "Simulasi Pembayaran QRIS (Mode Demo)",
		}); err != nil {
			utils.BadRequest(c, err.Error())
			return
		}
	}

	updated, _ := h.billingService.GetTagihanByID(ctx, id)
	utils.SuccessResponse(c, "Simulasi pembayaran QRIS berhasil!", gin.H{
		"paid":              true,
		"status_pembayaran": "lunas",
		"tagihan":           updated,
	})
}

// DokuNotification handles DOKU Jokul HTTP payment webhook callbacks.
func (h *BillingHandler) DokuNotification(c *gin.Context) {
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		utils.BadRequest(c, "Gagal membaca body notifikasi DOKU")
		return
	}

	var payload struct {
		Order struct {
			InvoiceNumber string `json:"invoice_number"`
		} `json:"order"`
		Transaction struct {
			Status string `json:"status"`
		} `json:"transaction"`
	}
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		utils.BadRequest(c, "Payload JSON notifikasi DOKU tidak valid")
		return
	}

	if h.dokuService != nil {
		clientID := c.GetHeader("Client-Id")
		reqID := c.GetHeader("Request-Id")
		reqTimestamp := c.GetHeader("Request-Timestamp")
		sig := c.GetHeader("Signature")
		if !h.dokuService.VerifyNotificationSignature(clientID, reqID, reqTimestamp, c.Request.URL.Path, sig, rawBody) {
			utils.ErrorResponse(c, 403, "Signature DOKU tidak valid")
			return
		}
	}

	ctx := c.Request.Context()
	tagihan, err := h.billingService.GetTagihanByOrderID(ctx, payload.Order.InvoiceNumber)
	if err != nil {
		utils.InternalError(c, "Gagal mencari tagihan")
		return
	}
	if tagihan == nil {
		utils.SuccessResponse(c, "Order tidak ditemukan (diabaikan)", nil)
		return
	}

	if strings.EqualFold(strings.TrimSpace(payload.Transaction.Status), "SUCCESS") && tagihan.StatusPembayaran != "lunas" {
		_ = h.billingService.BayarTagihan(ctx, tagihan.ID, dto.BayarTagihanRequest{
			MetodePembayaran: "qris",
			JumlahBayar:      tagihan.TotalTagihan,
			Catatan:          "Webhook QRIS DOKU (" + payload.Order.InvoiceNumber + ")",
		})
	}

	utils.SuccessResponse(c, "Notifikasi DOKU diproses", nil)
}

func (h *BillingHandler) MarkEmailSent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "ID tidak valid")
		return
	}
	tagihan, err := h.billingService.GetTagihanByID(c.Request.Context(), id)
	if err != nil || tagihan == nil {
		utils.NotFound(c, "Tagihan tidak ditemukan")
		return
	}
	if h.emailSender != nil && tagihan.Email != "" {
		if err := services.SendReceiptEmail(h.emailSender, tagihan.Email, tagihan); err != nil {
			utils.InternalError(c, "Gagal mengirim email kwitansi: "+err.Error())
			return
		}
	}
	if err := h.billingService.MarkEmailSent(c.Request.Context(), id); err != nil {
		utils.InternalError(c, "Gagal menandai status kirim email: "+err.Error())
		return
	}
	updated, _ := h.billingService.GetTagihanByID(c.Request.Context(), id)
	utils.SuccessResponse(c, "Salinan digital kwitansi ditandai terkirim", updated)
}

func (h *BillingHandler) GetRevenueStats(c *gin.Context) {
	stats, err := h.billingService.GetRevenueStats(c.Request.Context())
	if err != nil {
		utils.InternalError(c, "Gagal memuat statistik keuangan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Berhasil", stats)
}

// === PENGELUARAN KAS (Bidan) ===

func (h *BillingHandler) GetPengeluaran(c *gin.Context) {
	kategori := strings.TrimSpace(c.DefaultQuery("kategori", ""))
	search := strings.TrimSpace(c.Query("search"))
	p := utils.GetPaginationParams(c)

	list, total, err := h.pengeluaranRepo.FindAll(c.Request.Context(), kategori, search, p.Limit, p.Offset)
	if err != nil {
		utils.InternalError(c, "Gagal memuat riwayat pengeluaran kas: "+err.Error())
		return
	}
	if list == nil {
		list = []models.PengeluaranKas{}
	}
	utils.PaginatedResponse(c, "Berhasil", list, utils.BuildMeta(total, p))
}

func (h *BillingHandler) CreatePengeluaran(c *gin.Context) {
	var req dto.CreatePengeluaranRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data pengeluaran tidak valid: "+err.Error())
		return
	}
	utils.TrimStrings(
		&req.Tanggal, &req.NoBukti, &req.Kategori, &req.KategoriKey,
		&req.Deskripsi, &req.Penerima, &req.MetodeBayar, &req.Petugas,
	)
	if req.Kategori == "" || req.Deskripsi == "" || req.Penerima == "" {
		utils.BadRequest(c, "Kategori, deskripsi, dan penerima pengeluaran tidak boleh kosong")
		return
	}
	if req.Tanggal != "" {
		if _, parseErr := time.Parse("2006-01-02", req.Tanggal); parseErr != nil {
			utils.BadRequest(c, "Format tanggal pengeluaran tidak valid (gunakan YYYY-MM-DD)")
			return
		}
	}

	petugas := req.Petugas
	if petugas == "" {
		petugas = "Bidan Indah, S.Tr.Keb"
	}
	katKey := req.KategoriKey
	if katKey == "" {
		katKey = "operasional"
	}

	item := &models.PengeluaranKas{
		Tanggal:     req.Tanggal,
		NoBukti:     req.NoBukti,
		Kategori:    req.Kategori,
		KategoriKey: katKey,
		Deskripsi:   req.Deskripsi,
		Penerima:    req.Penerima,
		Nominal:     req.Nominal,
		MetodeBayar: req.MetodeBayar,
		Petugas:     petugas,
		Status:      "Lunas",
	}
	id, err := h.pengeluaranRepo.Create(c.Request.Context(), item)
	if err != nil {
		utils.InternalError(c, "Gagal menyimpan pengeluaran kas: "+err.Error())
		return
	}
	item.ID = id
	utils.CreatedResponse(c, "Pengeluaran kas berhasil dicatat", item)
}

func (h *BillingHandler) DeletePengeluaran(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		utils.BadRequest(c, "ID tidak valid")
		return
	}
	if err := h.pengeluaranRepo.Delete(c.Request.Context(), id); err != nil {
		utils.InternalError(c, "Gagal menghapus pengeluaran kas: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Pengeluaran kas berhasil dihapus", nil)
}

// === TAGIHAN PASIEN (Patient Portal) ===

func (h *BillingHandler) GetMyTagihan(c *gin.Context) {
	userID := c.GetInt("user_id")
	pasien, err := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Data pasien tidak ditemukan")
		return
	}

	tagihanList, err := h.billingService.GetTagihanByPasienID(c.Request.Context(), pasien.ID)
	if err != nil {
		utils.InternalError(c, "Gagal memuat riwayat tagihan: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Berhasil", tagihanList)
}

func (h *BillingHandler) GetMyTagihanByID(c *gin.Context) {
	userID := c.GetInt("user_id")
	pasien, err := h.pasienRepo.FindByUserID(c.Request.Context(), userID)
	if err != nil || pasien == nil {
		utils.NotFound(c, "Data pasien tidak ditemukan")
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "ID tidak valid")
		return
	}

	tagihan, err := h.billingService.GetTagihanByID(c.Request.Context(), id)
	if err != nil {
		utils.InternalError(c, "Gagal memuat detail tagihan: "+err.Error())
		return
	}
	if tagihan == nil {
		utils.NotFound(c, "Tagihan tidak ditemukan")
		return
	}

	// Security: verify patient ownership
	if tagihan.PasienID != pasien.ID {
		utils.Forbidden(c, "Anda tidak memiliki akses ke tagihan ini")
		return
	}

	utils.SuccessResponse(c, "Berhasil", tagihan)
}

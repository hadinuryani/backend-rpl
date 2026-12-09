package services

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/dto"
	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
)

type BillingService struct {
	billingRepo repositories.BillingRepo
	db          *sql.DB
}

func NewBillingService(billingRepo repositories.BillingRepo, db *sql.DB) *BillingService {
	return &BillingService{
		billingRepo: billingRepo,
		db:          db,
	}
}

func (s *BillingService) GetTarifLayanan(ctx context.Context, aktifOnly bool) ([]models.TarifLayanan, error) {
	return s.billingRepo.GetTarifLayanan(ctx, aktifOnly)
}

func (s *BillingService) CreateTarifLayanan(ctx context.Context, req dto.CreateTarifLayananRequest) (int, error) {
	req.KodeTarif = strings.TrimSpace(req.KodeTarif)
	req.NamaLayanan = strings.TrimSpace(req.NamaLayanan)
	req.Kategori = strings.ToLower(strings.TrimSpace(req.Kategori))
	req.Deskripsi = strings.TrimSpace(req.Deskripsi)
	if req.NamaLayanan == "" || req.Kategori == "" {
		return 0, fmt.Errorf("nama layanan dan kategori wajib diisi")
	}
	var deskripsi *string
	if req.Deskripsi != "" {
		deskripsi = &req.Deskripsi
	}
	t := models.TarifLayanan{
		KodeTarif:   req.KodeTarif,
		NamaLayanan: req.NamaLayanan,
		Kategori:    req.Kategori,
		Biaya:       req.Biaya,
		Deskripsi:   deskripsi,
	}
	return s.billingRepo.CreateTarifLayanan(ctx, t)
}

func (s *BillingService) UpdateTarifLayanan(ctx context.Context, id int, req dto.UpdateTarifLayananRequest) error {
	req.NamaLayanan = strings.TrimSpace(req.NamaLayanan)
	req.Kategori = strings.ToLower(strings.TrimSpace(req.Kategori))
	req.Deskripsi = strings.TrimSpace(req.Deskripsi)
	return s.billingRepo.UpdateTarifLayanan(ctx, id, req)
}

func (s *BillingService) DeleteTarifLayanan(ctx context.Context, id int) error {
	return s.billingRepo.DeleteTarifLayanan(ctx, id)
}

func (s *BillingService) GenerateInvoiceNumber() string {
	now := time.Now()
	dateStr := now.Format("20060102")
	nanoPart := (now.UnixNano() / 1000) % 1000000 // 6-digit microsecond
	return fmt.Sprintf("INV-%s-%06d", dateStr, nanoPart)
}

func (s *BillingService) GenerateKwitansiNumber() string {
	now := time.Now()
	return fmt.Sprintf("KW-%d-%04d", now.Year(), (now.UnixNano()/1000)%10000)
}

// CreateTagihanFromExamTx creates a bill automatically during examination completion.
func (s *BillingService) CreateTagihanFromExamTx(
	ctx context.Context,
	tx *sql.Tx,
	pasienID int,
	antrianID int,
	rekamMedisID int,
	layananIDs []int,
	resepItems []dto.DetailResepDTO,
) (int, error) {
	var items []models.TagihanItem
	var layananNames []string
	var totalLayanan float64
	var totalObat float64

	// If no service is picked, pick the default Consultation service if available
	if len(layananIDs) == 0 {
		var defID int
		var defNama string
		var defBiaya float64
		err := tx.QueryRowContext(ctx, "SELECT id, nama_layanan, biaya FROM tarif_layanan WHERE is_aktif = 1 ORDER BY id ASC LIMIT 1").Scan(&defID, &defNama, &defBiaya)
		if err == nil {
			layananIDs = append(layananIDs, defID)
		}
	}

	for _, lID := range layananIDs {
		var id int
		var nama string
		var biaya float64
		err := tx.QueryRowContext(ctx, "SELECT id, nama_layanan, biaya FROM tarif_layanan WHERE id = ?", lID).Scan(&id, &nama, &biaya)
		if err == nil {
			totalLayanan += biaya
			layananNames = append(layananNames, nama)
			layananIDVal := id
			items = append(items, models.TagihanItem{
				JenisItem:   "layanan",
				ItemID:      &layananIDVal,
				NamaItem:    nama,
				Jumlah:      1,
				HargaSatuan: biaya,
				Subtotal:    biaya,
			})
		}
	}

	for _, r := range resepItems {
		var id int
		var nama string
		var hargaJual float64
		err := tx.QueryRowContext(ctx, "SELECT id, nama_obat, harga_jual FROM obat WHERE id = ?", r.ObatID).Scan(&id, &nama, &hargaJual)
		if err == nil {
			sub := float64(r.Jumlah) * hargaJual
			totalObat += sub
			obatIDVal := id
			items = append(items, models.TagihanItem{
				JenisItem:   "obat",
				ItemID:      &obatIDVal,
				NamaItem:    nama,
				Jumlah:      r.Jumlah,
				HargaSatuan: hargaJual,
				Subtotal:    sub,
			})
		}
	}

	totalTagihan := totalLayanan + totalObat
	invoiceNo := s.GenerateInvoiceNumber()
	kwitansiNo := s.GenerateKwitansiNumber()
	var layananNamaPtr *string
	if len(layananNames) > 0 {
		joined := strings.Join(layananNames, ", ")
		layananNamaPtr = &joined
	}

	tagihan := models.Tagihan{
		NoInvoice:        invoiceNo,
		NoKwitansi:       &kwitansiNo,
		AntrianID:        &antrianID,
		PasienID:         pasienID,
		RekamMedisID:     &rekamMedisID,
		LayananNama:      layananNamaPtr,
		TotalLayanan:     totalLayanan,
		TotalObat:        totalObat,
		TotalTagihan:     totalTagihan,
		JumlahBayar:      0,
		Kembalian:        0,
		MetodePembayaran: "tunai",
		StatusPembayaran: "belum_lunas",
	}

	return s.billingRepo.CreateTagihanTx(ctx, tx, tagihan, items)
}

func (s *BillingService) CreateManualTagihan(ctx context.Context, req dto.CreateTagihanRequest) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var totalLayanan float64
	var totalObat float64
	var items []models.TagihanItem

	for _, it := range req.Items {
		it.JenisItem = strings.ToLower(strings.TrimSpace(it.JenisItem))
		it.NamaItem = strings.TrimSpace(it.NamaItem)
		if it.NamaItem == "" || it.Jumlah < 1 {
			return 0, fmt.Errorf("nama item wajib diisi dan jumlah minimal 1")
		}
		sub := float64(it.Jumlah) * it.HargaSatuan
		if it.JenisItem == "layanan" {
			totalLayanan += sub
		} else {
			totalObat += sub
		}
		items = append(items, models.TagihanItem{
			JenisItem:   it.JenisItem,
			ItemID:      it.ItemID,
			NamaItem:    it.NamaItem,
			Jumlah:      it.Jumlah,
			HargaSatuan: it.HargaSatuan,
			Subtotal:    sub,
		})
	}

	totalTagihan := totalLayanan + totalObat
	invoiceNo := s.GenerateInvoiceNumber()
	kwitansiNo := s.GenerateKwitansiNumber()

	var catatan *string
	if req.Catatan != "" {
		catatan = &req.Catatan
	}

	var layananNamaPtr *string
	for _, it := range req.Items {
		if it.JenisItem == "layanan" {
			ln := it.NamaItem
			layananNamaPtr = &ln
			break
		}
	}

	tagihan := models.Tagihan{
		NoInvoice:        invoiceNo,
		NoKwitansi:       &kwitansiNo,
		AntrianID:        req.AntrianID,
		PasienID:         req.PasienID,
		LayananNama:      layananNamaPtr,
		TotalLayanan:     totalLayanan,
		TotalObat:        totalObat,
		TotalTagihan:     totalTagihan,
		JumlahBayar:      0,
		Kembalian:        0,
		MetodePembayaran: "tunai",
		StatusPembayaran: "belum_lunas",
		Catatan:          catatan,
	}

	id, err := s.billingRepo.CreateTagihanTx(ctx, tx, tagihan, items)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (s *BillingService) GetTagihanByID(ctx context.Context, id int) (*models.Tagihan, error) {
	return s.billingRepo.GetTagihanByID(ctx, id)
}

func (s *BillingService) GetTagihanByOrderID(ctx context.Context, orderID string) (*models.Tagihan, error) {
	return s.billingRepo.GetTagihanByOrderID(ctx, orderID)
}

func (s *BillingService) SaveQRISInfo(ctx context.Context, id int, orderID, txID, qrisURL, qrisString string, expiredAt time.Time) error {
	return s.billingRepo.SaveQRISInfo(ctx, id, orderID, txID, qrisURL, qrisString, expiredAt)
}

func (s *BillingService) GetTagihanByPasienID(ctx context.Context, pasienID int) ([]models.Tagihan, error) {
	return s.billingRepo.GetTagihanByPasienID(ctx, pasienID)
}

func (s *BillingService) GetAllTagihan(ctx context.Context, status, search string, limit, offset int) ([]models.Tagihan, error) {
	return s.billingRepo.GetAllTagihan(ctx, status, search, limit, offset)
}

func (s *BillingService) BayarTagihan(ctx context.Context, id int, req dto.BayarTagihanRequest) error {
	req.MetodePembayaran = strings.ToLower(strings.TrimSpace(req.MetodePembayaran))
	req.Catatan = strings.TrimSpace(req.Catatan)

	if s.db != nil {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("gagal memulai transaksi pembayaran: %w", err)
		}
		defer tx.Rollback()

		var totalTagihan float64
		var statusPembayaran string
		err = tx.QueryRowContext(ctx, `SELECT total_tagihan, status_pembayaran FROM tagihan WHERE id = ? FOR UPDATE`, id).Scan(&totalTagihan, &statusPembayaran)
		if err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("tagihan tidak ditemukan")
			}
			return err
		}
		if statusPembayaran == "lunas" {
			return fmt.Errorf("tagihan ini sudah lunas")
		}

		var kembalian float64
		if req.MetodePembayaran == "tunai" {
			if req.JumlahBayar < totalTagihan {
				return fmt.Errorf("jumlah bayar tunai (Rp %.0f) kurang dari total tagihan (Rp %.0f)", req.JumlahBayar, totalTagihan)
			}
			kembalian = req.JumlahBayar - totalTagihan
		} else {
			req.JumlahBayar = totalTagihan
			kembalian = 0
		}

		if err := s.billingRepo.UpdatePembayaranTx(ctx, tx, id, req.JumlahBayar, kembalian, req.MetodePembayaran, req.Catatan); err != nil {
			return err
		}
		return tx.Commit()
	}

	tagihan, err := s.billingRepo.GetTagihanByID(ctx, id)
	if err != nil {
		return err
	}
	if tagihan == nil {
		return fmt.Errorf("tagihan tidak ditemukan")
	}
	if tagihan.StatusPembayaran == "lunas" {
		return fmt.Errorf("tagihan ini sudah lunas")
	}

	var kembalian float64
	if req.MetodePembayaran == "tunai" {
		if req.JumlahBayar < tagihan.TotalTagihan {
			return fmt.Errorf("jumlah bayar tunai (Rp %.0f) kurang dari total tagihan (Rp %.0f)", req.JumlahBayar, tagihan.TotalTagihan)
		}
		kembalian = req.JumlahBayar - tagihan.TotalTagihan
	} else {
		// Non-tunai (QRIS / Transfer)
		req.JumlahBayar = tagihan.TotalTagihan
		kembalian = 0
	}

	return s.billingRepo.UpdatePembayaranTx(ctx, nil, id, req.JumlahBayar, kembalian, req.MetodePembayaran, req.Catatan)
}

func (s *BillingService) MarkEmailSent(ctx context.Context, id int) error {
	return s.billingRepo.MarkEmailSent(ctx, id)
}

func (s *BillingService) UpdatePembayaranTx(ctx context.Context, tx *sql.Tx, id int, jumlahBayar, kembalian float64, metode, catatan string) error {
	return s.billingRepo.UpdatePembayaranTx(ctx, tx, id, jumlahBayar, kembalian, metode, catatan)
}

func (s *BillingService) GetRevenueStats(ctx context.Context) (*models.RevenueStats, error) {
	return s.billingRepo.GetRevenueStats(ctx)
}


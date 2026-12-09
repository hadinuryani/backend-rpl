package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/dto"
	"ic-plus-backend/models"
)

type BillingRepo interface {
	GetTarifLayanan(ctx context.Context, aktifOnly bool) ([]models.TarifLayanan, error)
	GetTarifLayananByID(ctx context.Context, id int) (*models.TarifLayanan, error)
	CreateTarifLayanan(ctx context.Context, t models.TarifLayanan) (int, error)
	UpdateTarifLayanan(ctx context.Context, id int, req dto.UpdateTarifLayananRequest) error
	DeleteTarifLayanan(ctx context.Context, id int) error

	CreateTagihanTx(ctx context.Context, tx *sql.Tx, tagihan models.Tagihan, items []models.TagihanItem) (int, error)
	GetTagihanByID(ctx context.Context, id int) (*models.Tagihan, error)
	GetTagihanByPasienID(ctx context.Context, pasienID int) ([]models.Tagihan, error)
	GetAllTagihan(ctx context.Context, status string, search string, limit, offset int) ([]models.Tagihan, error)
	UpdatePembayaranTx(ctx context.Context, tx *sql.Tx, id int, jumlahBayar, kembalian float64, metode, catatan string) error
	SaveQRISInfo(ctx context.Context, id int, orderID, txID, qrisURL, qrisString string, expiredAt time.Time) error
	GetTagihanByOrderID(ctx context.Context, orderID string) (*models.Tagihan, error)
	MarkEmailSent(ctx context.Context, id int) error
	GetRevenueStats(ctx context.Context) (*models.RevenueStats, error)
}

type billingRepository struct {
	db *sql.DB
}

func NewBillingRepository(db *sql.DB) BillingRepo {
	return &billingRepository{db: db}
}

func (r *billingRepository) GetTarifLayanan(ctx context.Context, aktifOnly bool) ([]models.TarifLayanan, error) {
	query := `SELECT id, COALESCE(kode_tarif, CONCAT('TRF-', LPAD(id, 3, '0'))), nama_layanan, kategori, biaya, deskripsi, is_aktif, created_at, updated_at FROM tarif_layanan`
	if aktifOnly {
		query += ` WHERE is_aktif = 1`
	}
	query += ` ORDER BY id ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query tarif: %w", err)
	}
	defer rows.Close()

	var result []models.TarifLayanan
	for rows.Next() {
		var t models.TarifLayanan
		var deskripsi sql.NullString
		if err := rows.Scan(&t.ID, &t.KodeTarif, &t.NamaLayanan, &t.Kategori, &t.Biaya, &deskripsi, &t.IsAktif, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan tarif: %w", err)
		}
		if deskripsi.Valid {
			t.Deskripsi = &deskripsi.String
		}
		result = append(result, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tarif: %w", err)
	}
	return result, nil
}

func (r *billingRepository) GetTarifLayananByID(ctx context.Context, id int) (*models.TarifLayanan, error) {
	query := `SELECT id, COALESCE(kode_tarif, CONCAT('TRF-', LPAD(id, 3, '0'))), nama_layanan, kategori, biaya, deskripsi, is_aktif, created_at, updated_at FROM tarif_layanan WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)

	var t models.TarifLayanan
	var deskripsi sql.NullString
	if err := row.Scan(&t.ID, &t.KodeTarif, &t.NamaLayanan, &t.Kategori, &t.Biaya, &deskripsi, &t.IsAktif, &t.CreatedAt, &t.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan tarif by id: %w", err)
	}
	if deskripsi.Valid {
		t.Deskripsi = &deskripsi.String
	}
	return &t, nil
}

func (r *billingRepository) CreateTarifLayanan(ctx context.Context, t models.TarifLayanan) (int, error) {
	query := `INSERT INTO tarif_layanan (kode_tarif, nama_layanan, kategori, biaya, deskripsi, is_aktif) VALUES (?, ?, ?, ?, ?, 1)`
	res, err := r.db.ExecContext(ctx, query, t.KodeTarif, t.NamaLayanan, t.Kategori, t.Biaya, t.Deskripsi)
	if err != nil {
		return 0, fmt.Errorf("insert tarif: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if t.KodeTarif == "" {
		kode := fmt.Sprintf("TRF-%03d", id)
		_, _ = r.db.ExecContext(ctx, `UPDATE tarif_layanan SET kode_tarif = ? WHERE id = ?`, kode, id)
	}
	return int(id), nil
}

func (r *billingRepository) UpdateTarifLayanan(ctx context.Context, id int, req dto.UpdateTarifLayananRequest) error {
	query := `UPDATE tarif_layanan SET `
	var args []interface{}
	var fields []string

	if req.NamaLayanan != "" {
		fields = append(fields, "nama_layanan = ?")
		args = append(args, req.NamaLayanan)
	}
	if req.Kategori != "" {
		fields = append(fields, "kategori = ?")
		args = append(args, req.Kategori)
	}
	if req.Biaya != nil {
		fields = append(fields, "biaya = ?")
		args = append(args, *req.Biaya)
	}
	if req.Deskripsi != "" {
		fields = append(fields, "deskripsi = ?")
		args = append(args, req.Deskripsi)
	}
	if req.IsAktif != nil {
		fields = append(fields, "is_aktif = ?")
		args = append(args, *req.IsAktif)
	}

	if len(fields) == 0 {
		return nil
	}

	query += fields[0]
	for i := 1; i < len(fields); i++ {
		query += ", " + fields[i]
	}
	query += " WHERE id = ?"
	args = append(args, id)

	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *billingRepository) DeleteTarifLayanan(ctx context.Context, id int) error {
	// Soft-delete by setting is_aktif = 0
	query := `UPDATE tarif_layanan SET is_aktif = 0 WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *billingRepository) CreateTagihanTx(ctx context.Context, tx *sql.Tx, tagihan models.Tagihan, items []models.TagihanItem) (int, error) {
	insertTagihan := `
		INSERT INTO tagihan (
			no_invoice, no_kwitansi, antrian_id, pasien_id, rekam_medis_id, layanan_nama,
			total_layanan, total_obat, total_tagihan, jumlah_bayar, kembalian,
			metode_pembayaran, status_pembayaran, dibayar_pada, waktu_bayar, email_terkirim, catatan
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	res, err := tx.ExecContext(ctx, insertTagihan,
		tagihan.NoInvoice, tagihan.NoKwitansi, tagihan.AntrianID, tagihan.PasienID, tagihan.RekamMedisID, tagihan.LayananNama,
		tagihan.TotalLayanan, tagihan.TotalObat, tagihan.TotalTagihan,
		tagihan.JumlahBayar, tagihan.Kembalian,
		tagihan.MetodePembayaran, tagihan.StatusPembayaran, tagihan.DibayarPada, tagihan.WaktuBayar, tagihan.EmailTerkirim, tagihan.Catatan,
	)
	if err != nil {
		return 0, fmt.Errorf("insert tagihan: %w", err)
	}

	tagihanID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	insertItem := `
		INSERT INTO tagihan_item (tagihan_id, jenis_item, item_id, nama_item, jumlah, harga_satuan, subtotal)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	for _, it := range items {
		_, err := tx.ExecContext(ctx, insertItem,
			tagihanID, it.JenisItem, it.ItemID, it.NamaItem, it.Jumlah, it.HargaSatuan, it.Subtotal,
		)
		if err != nil {
			return 0, fmt.Errorf("insert tagihan_item: %w", err)
		}
	}

	return int(tagihanID), nil
}

func (r *billingRepository) fetchTagihanItems(ctx context.Context, tagihanID int) []models.TagihanItem {
	itemQuery := `
		SELECT id, tagihan_id, jenis_item, item_id, nama_item, jumlah, harga_satuan, subtotal
		FROM tagihan_item
		WHERE tagihan_id = ?
		ORDER BY id ASC
	`
	iRows, err := r.db.QueryContext(ctx, itemQuery, tagihanID)
	if err != nil {
		return nil
	}
	defer iRows.Close()

	var items []models.TagihanItem
	for iRows.Next() {
		var it models.TagihanItem
		var itemID sql.NullInt64
		if err := iRows.Scan(&it.ID, &it.TagihanID, &it.JenisItem, &itemID, &it.NamaItem, &it.Jumlah, &it.HargaSatuan, &it.Subtotal); err == nil {
			if itemID.Valid {
				iid := int(itemID.Int64)
				it.ItemID = &iid
			}
			items = append(items, it)
		}
	}
	return items
}

func (r *billingRepository) GetTagihanByID(ctx context.Context, id int) (*models.Tagihan, error) {
	query := `
		SELECT 
			t.id, t.no_invoice, t.no_kwitansi, t.antrian_id, t.pasien_id, t.rekam_medis_id, t.layanan_nama,
			t.total_layanan, t.total_obat, t.total_tagihan, t.jumlah_bayar, t.kembalian,
			t.metode_pembayaran, t.status_pembayaran, t.dibayar_pada, t.waktu_bayar, COALESCE(t.email_terkirim, 0),
			t.midtrans_order_id, t.midtrans_transaction_id, t.qris_url, t.qris_string, t.qris_expired_at,
			t.catatan, t.created_at, t.updated_at,
			p.nama_lengkap AS nama_pasien, COALESCE(p.no_rm, ''), COALESCE(u.email, ''), p.no_wa,
			COALESCE(a.no_antrian, '-') AS no_antrian
		FROM tagihan t
		JOIN pasien p ON t.pasien_id = p.id
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN antrian a ON t.antrian_id = a.id
		WHERE t.id = ?
	`
	row := r.db.QueryRowContext(ctx, query, id)

	var t models.Tagihan
	var dibayarPada, qrisExp sql.NullTime
	var noKwitansi, layananNama, waktuBayar, orderID, txID, qrisURL, qrisStr, catatan sql.NullString
	var antrianID, rmID sql.NullInt64

	err := row.Scan(
		&t.ID, &t.NoInvoice, &noKwitansi, &antrianID, &t.PasienID, &rmID, &layananNama,
		&t.TotalLayanan, &t.TotalObat, &t.TotalTagihan, &t.JumlahBayar, &t.Kembalian,
		&t.MetodePembayaran, &t.StatusPembayaran, &dibayarPada, &waktuBayar, &t.EmailTerkirim,
		&orderID, &txID, &qrisURL, &qrisStr, &qrisExp,
		&catatan, &t.CreatedAt, &t.UpdatedAt,
		&t.NamaPasien, &t.NoRM, &t.Email, &t.NoWA, &t.NoAntrian,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("query tagihan by id: %w", err)
	}

	if noKwitansi.Valid { t.NoKwitansi = &noKwitansi.String }
	if layananNama.Valid { t.LayananNama = &layananNama.String }
	if antrianID.Valid { aid := int(antrianID.Int64); t.AntrianID = &aid }
	if rmID.Valid { rid := int(rmID.Int64); t.RekamMedisID = &rid }
	if dibayarPada.Valid { t.DibayarPada = &dibayarPada.Time }
	if waktuBayar.Valid { t.WaktuBayar = &waktuBayar.String }
	if orderID.Valid { t.MidtransOrderID = &orderID.String }
	if txID.Valid { t.MidtransTransactionID = &txID.String }
	if qrisURL.Valid { t.QRISUrl = &qrisURL.String }
	if qrisStr.Valid { t.QRISString = &qrisStr.String }
	if qrisExp.Valid { t.QRISExpiredAt = &qrisExp.Time }
	if catatan.Valid { t.Catatan = &catatan.String }

	t.Items = r.fetchTagihanItems(ctx, t.ID)
	return &t, nil
}

func (r *billingRepository) GetTagihanByOrderID(ctx context.Context, orderID string) (*models.Tagihan, error) {
	var id int
	err := r.db.QueryRowContext(ctx, `SELECT id FROM tagihan WHERE midtrans_order_id = ? LIMIT 1`, strings.TrimSpace(orderID)).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("query tagihan by order_id: %w", err)
	}
	return r.GetTagihanByID(ctx, id)
}

func (r *billingRepository) SaveQRISInfo(ctx context.Context, id int, orderID, txID, qrisURL, qrisString string, expiredAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE tagihan
		SET midtrans_order_id = ?,
		    midtrans_transaction_id = NULLIF(?, ''),
		    qris_url = NULLIF(?, ''),
		    qris_string = NULLIF(?, ''),
		    qris_expired_at = ?
		WHERE id = ?
	`, orderID, txID, qrisURL, qrisString, expiredAt, id)
	return err
}

func (r *billingRepository) GetTagihanByPasienID(ctx context.Context, pasienID int) ([]models.Tagihan, error) {
	query := `
		SELECT 
			t.id, t.no_invoice, t.no_kwitansi, t.antrian_id, t.pasien_id, t.rekam_medis_id, t.layanan_nama,
			t.total_layanan, t.total_obat, t.total_tagihan, t.jumlah_bayar, t.kembalian,
			t.metode_pembayaran, t.status_pembayaran, t.dibayar_pada, t.waktu_bayar, COALESCE(t.email_terkirim, 0), t.catatan,
			t.created_at, t.updated_at,
			p.nama_lengkap AS nama_pasien, COALESCE(p.no_rm, ''), COALESCE(u.email, ''), p.no_wa,
			COALESCE(a.no_antrian, '-') AS no_antrian
		FROM tagihan t
		JOIN pasien p ON t.pasien_id = p.id
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN antrian a ON t.antrian_id = a.id
		WHERE t.pasien_id = ?
		ORDER BY t.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, pasienID)
	if err != nil {
		return nil, fmt.Errorf("query tagihan by pasien: %w", err)
	}
	defer rows.Close()

	var result []models.Tagihan
	for rows.Next() {
		var t models.Tagihan
		var dibayarPada sql.NullTime
		var noKwitansi, layananNama, waktuBayar, catatan sql.NullString
		var antrianID, rmID sql.NullInt64

		if err := rows.Scan(
			&t.ID, &t.NoInvoice, &noKwitansi, &antrianID, &t.PasienID, &rmID, &layananNama,
			&t.TotalLayanan, &t.TotalObat, &t.TotalTagihan, &t.JumlahBayar, &t.Kembalian,
			&t.MetodePembayaran, &t.StatusPembayaran, &dibayarPada, &waktuBayar, &t.EmailTerkirim, &catatan,
			&t.CreatedAt, &t.UpdatedAt,
			&t.NamaPasien, &t.NoRM, &t.Email, &t.NoWA, &t.NoAntrian,
		); err != nil {
			return nil, fmt.Errorf("scan tagihan pasien: %w", err)
		}

		if noKwitansi.Valid { t.NoKwitansi = &noKwitansi.String }
		if layananNama.Valid { t.LayananNama = &layananNama.String }
		if antrianID.Valid { aid := int(antrianID.Int64); t.AntrianID = &aid }
		if rmID.Valid { rid := int(rmID.Int64); t.RekamMedisID = &rid }
		if dibayarPada.Valid { t.DibayarPada = &dibayarPada.Time }
		if waktuBayar.Valid { t.WaktuBayar = &waktuBayar.String }
		if catatan.Valid { t.Catatan = &catatan.String }
		result = append(result, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tagihan by pasien: %w", err)
	}
	for i := range result {
		result[i].Items = r.fetchTagihanItems(ctx, result[i].ID)
	}

	return result, nil
}

func (r *billingRepository) GetAllTagihan(ctx context.Context, status string, search string, limit, offset int) ([]models.Tagihan, error) {
	status = strings.TrimSpace(status)
	search = strings.TrimSpace(search)
	query := `
		SELECT 
			t.id, t.no_invoice, t.no_kwitansi, t.antrian_id, t.pasien_id, t.rekam_medis_id, t.layanan_nama,
			t.total_layanan, t.total_obat, t.total_tagihan, t.jumlah_bayar, t.kembalian,
			t.metode_pembayaran, t.status_pembayaran, t.dibayar_pada, t.waktu_bayar, COALESCE(t.email_terkirim, 0), t.catatan,
			t.created_at, t.updated_at,
			p.nama_lengkap AS nama_pasien, COALESCE(p.no_rm, ''), COALESCE(u.email, ''), p.no_wa,
			COALESCE(a.no_antrian, '-') AS no_antrian
		FROM tagihan t
		JOIN pasien p ON t.pasien_id = p.id
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN antrian a ON t.antrian_id = a.id
		WHERE 1=1
	`
	var args []interface{}

	if status != "" && status != "semua" {
		query += " AND t.status_pembayaran = ?"
		args = append(args, status)
	}
	if search != "" {
		query += " AND (p.nama_lengkap LIKE ? OR t.no_invoice LIKE ? OR t.no_kwitansi LIKE ? OR p.no_rm LIKE ?)"
		likeName := "%" + search + "%"
		likePrefix := search + "%"
		args = append(args, likeName, likePrefix, likePrefix, likePrefix)
	}

	query += " ORDER BY t.created_at DESC LIMIT ? OFFSET ?"
	if limit <= 0 {
		limit = 50
	}
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query all tagihan: %w", err)
	}
	defer rows.Close()

	var result []models.Tagihan
	for rows.Next() {
		var t models.Tagihan
		var dibayarPada sql.NullTime
		var noKwitansi, layananNama, waktuBayar, catatan sql.NullString
		var antrianID, rmID sql.NullInt64

		if err := rows.Scan(
			&t.ID, &t.NoInvoice, &noKwitansi, &antrianID, &t.PasienID, &rmID, &layananNama,
			&t.TotalLayanan, &t.TotalObat, &t.TotalTagihan, &t.JumlahBayar, &t.Kembalian,
			&t.MetodePembayaran, &t.StatusPembayaran, &dibayarPada, &waktuBayar, &t.EmailTerkirim, &catatan,
			&t.CreatedAt, &t.UpdatedAt,
			&t.NamaPasien, &t.NoRM, &t.Email, &t.NoWA, &t.NoAntrian,
		); err != nil {
			return nil, fmt.Errorf("scan tagihan: %w", err)
		}

		if noKwitansi.Valid { t.NoKwitansi = &noKwitansi.String }
		if layananNama.Valid { t.LayananNama = &layananNama.String }
		if antrianID.Valid { aid := int(antrianID.Int64); t.AntrianID = &aid }
		if rmID.Valid { rid := int(rmID.Int64); t.RekamMedisID = &rid }
		if dibayarPada.Valid { t.DibayarPada = &dibayarPada.Time }
		if waktuBayar.Valid { t.WaktuBayar = &waktuBayar.String }
		if catatan.Valid { t.Catatan = &catatan.String }
		result = append(result, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate all tagihan: %w", err)
	}
	for i := range result {
		result[i].Items = r.fetchTagihanItems(ctx, result[i].ID)
	}

	return result, nil
}

func (r *billingRepository) UpdatePembayaranTx(ctx context.Context, tx *sql.Tx, id int, jumlahBayar, kembalian float64, metode, catatan string) error {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)
	waktuBayar := now.Format("15:04") + " WIB"
	noKwitansi := fmt.Sprintf("KW-%d-%04d", now.Year(), id)
	query := `
		UPDATE tagihan 
		SET status_pembayaran = 'lunas',
		    jumlah_bayar = ?,
		    kembalian = ?,
		    metode_pembayaran = ?,
		    dibayar_pada = ?,
		    waktu_bayar = COALESCE(waktu_bayar, ?),
		    no_kwitansi = COALESCE(no_kwitansi, ?),
		    catatan = COALESCE(NULLIF(?, ''), catatan)
		WHERE id = ? AND status_pembayaran != 'lunas'
	`
	var res sql.Result
	var err error
	if tx != nil {
		res, err = tx.ExecContext(ctx, query, jumlahBayar, kembalian, metode, now, waktuBayar, noKwitansi, catatan, id)
	} else {
		res, err = r.db.ExecContext(ctx, query, jumlahBayar, kembalian, metode, now, waktuBayar, noKwitansi, catatan, id)
	}
	if err != nil {
		return err
	}
	if affected, affErr := res.RowsAffected(); affErr == nil && affected == 0 {
		return fmt.Errorf("tagihan ini sudah lunas atau tidak ditemukan")
	}
	return nil
}

func (r *billingRepository) MarkEmailSent(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE tagihan SET email_terkirim = 1 WHERE id = ?`, id)
	return err
}

func (r *billingRepository) GetRevenueStats(ctx context.Context) (*models.RevenueStats, error) {
	stats := &models.RevenueStats{}

	// Hari ini (SARGable range)
	todayQuery := `
		SELECT COALESCE(SUM(total_tagihan), 0)
		FROM tagihan
		WHERE status_pembayaran = 'lunas'
		  AND dibayar_pada >= CURDATE()
		  AND dibayar_pada < DATE_ADD(CURDATE(), INTERVAL 1 DAY)
	`
	_ = r.db.QueryRowContext(ctx, todayQuery).Scan(&stats.PendapatanHariIni)

	// Bulan ini (SARGable range)
	monthQuery := `
		SELECT COALESCE(SUM(total_tagihan), 0)
		FROM tagihan
		WHERE status_pembayaran = 'lunas'
		  AND dibayar_pada >= DATE_FORMAT(CURDATE(), '%Y-%m-01')
		  AND dibayar_pada < DATE_ADD(DATE_FORMAT(CURDATE(), '%Y-%m-01'), INTERVAL 1 MONTH)
	`
	_ = r.db.QueryRowContext(ctx, monthQuery).Scan(&stats.PendapatanBulanIni)

	// Total semua pemasukan lunas & total pengeluaran
	_ = r.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(total_tagihan), 0) FROM tagihan WHERE status_pembayaran = 'lunas'`).Scan(&stats.TotalPemasukan)
	_ = r.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(nominal), 0) FROM pengeluaran_kas`).Scan(&stats.TotalPengeluaran)
	stats.SaldoKasBersih = stats.TotalPemasukan - stats.TotalPengeluaran

	// Counts
	countsQuery := `
		SELECT 
			COALESCE(SUM(CASE WHEN status_pembayaran = 'lunas' THEN 1 ELSE 0 END), 0) AS lunas_count,
			COALESCE(SUM(CASE WHEN status_pembayaran = 'belum_lunas' THEN 1 ELSE 0 END), 0) AS pending_count,
			COALESCE(SUM(CASE WHEN status_pembayaran = 'belum_lunas' THEN total_tagihan ELSE 0 END), 0) AS pending_nominal
		FROM tagihan
	`
	_ = r.db.QueryRowContext(ctx, countsQuery).Scan(&stats.TagihanLunasCount, &stats.TagihanPendingCount, &stats.NominalPending)

	return stats, nil
}

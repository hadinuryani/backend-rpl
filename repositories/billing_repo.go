package repositories

import (
	"context"
	"database/sql"
	"fmt"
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
	GetRevenueStats(ctx context.Context) (*models.RevenueStats, error)
}

type billingRepository struct {
	db *sql.DB
}

func NewBillingRepository(db *sql.DB) BillingRepo {
	return &billingRepository{db: db}
}

func (r *billingRepository) GetTarifLayanan(ctx context.Context, aktifOnly bool) ([]models.TarifLayanan, error) {
	query := `SELECT id, nama_layanan, kategori, biaya, deskripsi, is_aktif, created_at, updated_at FROM tarif_layanan`
	if aktifOnly {
		query += ` WHERE is_aktif = 1`
	}
	query += ` ORDER BY kategori ASC, nama_layanan ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query tarif: %w", err)
	}
	defer rows.Close()

	var result []models.TarifLayanan
	for rows.Next() {
		var t models.TarifLayanan
		var deskripsi sql.NullString
		if err := rows.Scan(&t.ID, &t.NamaLayanan, &t.Kategori, &t.Biaya, &deskripsi, &t.IsAktif, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan tarif: %w", err)
		}
		if deskripsi.Valid {
			t.Deskripsi = &deskripsi.String
		}
		result = append(result, t)
	}
	return result, nil
}

func (r *billingRepository) GetTarifLayananByID(ctx context.Context, id int) (*models.TarifLayanan, error) {
	query := `SELECT id, nama_layanan, kategori, biaya, deskripsi, is_aktif, created_at, updated_at FROM tarif_layanan WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)

	var t models.TarifLayanan
	var deskripsi sql.NullString
	if err := row.Scan(&t.ID, &t.NamaLayanan, &t.Kategori, &t.Biaya, &deskripsi, &t.IsAktif, &t.CreatedAt, &t.UpdatedAt); err != nil {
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
	query := `INSERT INTO tarif_layanan (nama_layanan, kategori, biaya, deskripsi, is_aktif) VALUES (?, ?, ?, ?, 1)`
	res, err := r.db.ExecContext(ctx, query, t.NamaLayanan, t.Kategori, t.Biaya, t.Deskripsi)
	if err != nil {
		return 0, fmt.Errorf("insert tarif: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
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
			no_invoice, antrian_id, pasien_id, rekam_medis_id,
			total_layanan, total_obat, total_tagihan, jumlah_bayar, kembalian,
			metode_pembayaran, status_pembayaran, catatan
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	res, err := tx.ExecContext(ctx, insertTagihan,
		tagihan.NoInvoice, tagihan.AntrianID, tagihan.PasienID, tagihan.RekamMedisID,
		tagihan.TotalLayanan, tagihan.TotalObat, tagihan.TotalTagihan,
		tagihan.JumlahBayar, tagihan.Kembalian,
		tagihan.MetodePembayaran, tagihan.StatusPembayaran, tagihan.Catatan,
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

func (r *billingRepository) GetTagihanByID(ctx context.Context, id int) (*models.Tagihan, error) {
	query := `
		SELECT 
			t.id, t.no_invoice, t.antrian_id, t.pasien_id, t.rekam_medis_id,
			t.total_layanan, t.total_obat, t.total_tagihan, t.jumlah_bayar, t.kembalian,
			t.metode_pembayaran, t.status_pembayaran, t.dibayar_pada, t.catatan,
			t.created_at, t.updated_at,
			p.nama_lengkap AS nama_pasien, p.no_wa,
			COALESCE(a.no_antrian, '-') AS no_antrian
		FROM tagihan t
		JOIN pasien p ON t.pasien_id = p.id
		LEFT JOIN antrian a ON t.antrian_id = a.id
		WHERE t.id = ?
	`
	row := r.db.QueryRowContext(ctx, query, id)

	var t models.Tagihan
	var dibayarPada sql.NullTime
	var catatan sql.NullString
	var antrianID, rmID sql.NullInt64

	err := row.Scan(
		&t.ID, &t.NoInvoice, &antrianID, &t.PasienID, &rmID,
		&t.TotalLayanan, &t.TotalObat, &t.TotalTagihan, &t.JumlahBayar, &t.Kembalian,
		&t.MetodePembayaran, &t.StatusPembayaran, &dibayarPada, &catatan,
		&t.CreatedAt, &t.UpdatedAt,
		&t.NamaPasien, &t.NoWA, &t.NoAntrian,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("query tagihan by id: %w", err)
	}

	if antrianID.Valid {
		aid := int(antrianID.Int64)
		t.AntrianID = &aid
	}
	if rmID.Valid {
		rid := int(rmID.Int64)
		t.RekamMedisID = &rid
	}
	if dibayarPada.Valid {
		t.DibayarPada = &dibayarPada.Time
	}
	if catatan.Valid {
		t.Catatan = &catatan.String
	}

	// Fetch items
	itemQuery := `
		SELECT id, tagihan_id, jenis_item, item_id, nama_item, jumlah, harga_satuan, subtotal
		FROM tagihan_item
		WHERE tagihan_id = ?
		ORDER BY id ASC
	`
	iRows, err := r.db.QueryContext(ctx, itemQuery, t.ID)
	if err == nil {
		defer iRows.Close()
		for iRows.Next() {
			var it models.TagihanItem
			var itemID sql.NullInt64
			if err := iRows.Scan(&it.ID, &it.TagihanID, &it.JenisItem, &itemID, &it.NamaItem, &it.Jumlah, &it.HargaSatuan, &it.Subtotal); err == nil {
				if itemID.Valid {
					iid := int(itemID.Int64)
					it.ItemID = &iid
				}
				t.Items = append(t.Items, it)
			}
		}
	}

	return &t, nil
}

func (r *billingRepository) GetTagihanByPasienID(ctx context.Context, pasienID int) ([]models.Tagihan, error) {
	query := `
		SELECT 
			t.id, t.no_invoice, t.antrian_id, t.pasien_id, t.rekam_medis_id,
			t.total_layanan, t.total_obat, t.total_tagihan, t.jumlah_bayar, t.kembalian,
			t.metode_pembayaran, t.status_pembayaran, t.dibayar_pada, t.catatan,
			t.created_at, t.updated_at,
			p.nama_lengkap AS nama_pasien, p.no_wa,
			COALESCE(a.no_antrian, '-') AS no_antrian
		FROM tagihan t
		JOIN pasien p ON t.pasien_id = p.id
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
		var catatan sql.NullString
		var antrianID, rmID sql.NullInt64

		if err := rows.Scan(
			&t.ID, &t.NoInvoice, &antrianID, &t.PasienID, &rmID,
			&t.TotalLayanan, &t.TotalObat, &t.TotalTagihan, &t.JumlahBayar, &t.Kembalian,
			&t.MetodePembayaran, &t.StatusPembayaran, &dibayarPada, &catatan,
			&t.CreatedAt, &t.UpdatedAt,
			&t.NamaPasien, &t.NoWA, &t.NoAntrian,
		); err != nil {
			return nil, fmt.Errorf("scan tagihan pasien: %w", err)
		}

		if antrianID.Valid {
			aid := int(antrianID.Int64)
			t.AntrianID = &aid
		}
		if rmID.Valid {
			rid := int(rmID.Int64)
			t.RekamMedisID = &rid
		}
		if dibayarPada.Valid {
			t.DibayarPada = &dibayarPada.Time
		}
		if catatan.Valid {
			t.Catatan = &catatan.String
		}
		result = append(result, t)
	}

	return result, nil
}

func (r *billingRepository) GetAllTagihan(ctx context.Context, status string, search string, limit, offset int) ([]models.Tagihan, error) {
	query := `
		SELECT 
			t.id, t.no_invoice, t.antrian_id, t.pasien_id, t.rekam_medis_id,
			t.total_layanan, t.total_obat, t.total_tagihan, t.jumlah_bayar, t.kembalian,
			t.metode_pembayaran, t.status_pembayaran, t.dibayar_pada, t.catatan,
			t.created_at, t.updated_at,
			p.nama_lengkap AS nama_pasien, p.no_wa,
			COALESCE(a.no_antrian, '-') AS no_antrian
		FROM tagihan t
		JOIN pasien p ON t.pasien_id = p.id
		LEFT JOIN antrian a ON t.antrian_id = a.id
		WHERE 1=1
	`
	var args []interface{}

	if status != "" && status != "semua" {
		query += " AND t.status_pembayaran = ?"
		args = append(args, status)
	}
	if search != "" {
		query += " AND (p.nama_lengkap LIKE ? OR t.no_invoice LIKE ?)"
		like := "%" + search + "%"
		args = append(args, like, like)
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
		var catatan sql.NullString
		var antrianID, rmID sql.NullInt64

		if err := rows.Scan(
			&t.ID, &t.NoInvoice, &antrianID, &t.PasienID, &rmID,
			&t.TotalLayanan, &t.TotalObat, &t.TotalTagihan, &t.JumlahBayar, &t.Kembalian,
			&t.MetodePembayaran, &t.StatusPembayaran, &dibayarPada, &catatan,
			&t.CreatedAt, &t.UpdatedAt,
			&t.NamaPasien, &t.NoWA, &t.NoAntrian,
		); err != nil {
			return nil, fmt.Errorf("scan tagihan: %w", err)
		}

		if antrianID.Valid {
			aid := int(antrianID.Int64)
			t.AntrianID = &aid
		}
		if rmID.Valid {
			rid := int(rmID.Int64)
			t.RekamMedisID = &rid
		}
		if dibayarPada.Valid {
			t.DibayarPada = &dibayarPada.Time
		}
		if catatan.Valid {
			t.Catatan = &catatan.String
		}
		result = append(result, t)
	}

	return result, nil
}

func (r *billingRepository) UpdatePembayaranTx(ctx context.Context, tx *sql.Tx, id int, jumlahBayar, kembalian float64, metode, catatan string) error {
	now := time.Now()
	query := `
		UPDATE tagihan 
		SET status_pembayaran = 'lunas',
		    jumlah_bayar = ?,
		    kembalian = ?,
		    metode_pembayaran = ?,
		    dibayar_pada = ?,
		    catatan = COALESCE(NULLIF(?, ''), catatan)
		WHERE id = ?
	`
	var err error
	if tx != nil {
		_, err = tx.ExecContext(ctx, query, jumlahBayar, kembalian, metode, now, catatan, id)
	} else {
		_, err = r.db.ExecContext(ctx, query, jumlahBayar, kembalian, metode, now, catatan, id)
	}
	return err
}

func (r *billingRepository) GetRevenueStats(ctx context.Context) (*models.RevenueStats, error) {
	stats := &models.RevenueStats{}

	// Hari ini
	todayQuery := `
		SELECT COALESCE(SUM(total_tagihan), 0)
		FROM tagihan
		WHERE status_pembayaran = 'lunas' AND DATE(dibayar_pada) = CURDATE()
	`
	_ = r.db.QueryRowContext(ctx, todayQuery).Scan(&stats.PendapatanHariIni)

	// Bulan ini
	monthQuery := `
		SELECT COALESCE(SUM(total_tagihan), 0)
		FROM tagihan
		WHERE status_pembayaran = 'lunas' AND MONTH(dibayar_pada) = MONTH(CURDATE()) AND YEAR(dibayar_pada) = YEAR(CURDATE())
	`
	_ = r.db.QueryRowContext(ctx, monthQuery).Scan(&stats.PendapatanBulanIni)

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

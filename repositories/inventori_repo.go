package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/models"
)

type InventoriRepository struct {
	db *sql.DB
}

func NewInventoriRepository(db *sql.DB) *InventoriRepository {
	return &InventoriRepository{db: db}
}

// --- Obat CRUD ---

func (r *InventoriRepository) CreateObat(ctx context.Context, nama, kategori, satuan string, stokMin int) (*models.Obat, error) {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO obat (nama_obat, kategori, satuan, stok_minimum)
		 VALUES (?,?,?,?)`,
		nama, kategori, satuan, stokMin,
	)
	if err != nil {
		return nil, fmt.Errorf("create obat: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	o := &models.Obat{}
	err = r.db.QueryRowContext(ctx,
		`SELECT id, nama_obat, kategori, satuan, stok_minimum, created_at, updated_at FROM obat WHERE id=?`, id,
	).Scan(&o.ID, &o.NamaObat, &o.Kategori, &o.Satuan, &o.StokMinimum, &o.CreatedAt, &o.UpdatedAt)
	return o, err
}

func (r *InventoriRepository) CreateObatWithInventori(ctx context.Context, nama, kategori, satuan string, stokMin, jumlahStok int, tanggalKadaluarsa *time.Time, batchNumber *string) (*models.Obat, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		`INSERT INTO obat (nama_obat, kategori, satuan, stok_minimum)
		 VALUES (?,?,?,?)`,
		nama, kategori, satuan, stokMin,
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	statusStok := calculateStatusStok(jumlahStok, stokMin, tanggalKadaluarsa)
	_, err = tx.ExecContext(ctx,
		`INSERT INTO inventori (obat_id, jumlah_stok, tanggal_kadaluarsa, batch_number, status_stok)
		 VALUES (?,?,?,?,?)`,
		id, jumlahStok, tanggalKadaluarsa, batchNumber, statusStok,
	)
	if err != nil {
		return nil, err
	}

	kode := fmt.Sprintf("OBT-%03d", id)
	_, _ = tx.ExecContext(ctx, `UPDATE obat SET kode_obat = COALESCE(NULLIF(kode_obat,''), ?) WHERE id = ?`, kode, id)

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	o := &models.Obat{}
	err = r.db.QueryRowContext(ctx,
		`SELECT id, COALESCE(kode_obat, CONCAT('OBT-', LPAD(id,3,'0'))), nama_obat, kategori, satuan, stok_minimum, harga_beli, harga_jual, COALESCE(suhu_simpan, 'Suhu Kamar (<25C)'), created_at, updated_at FROM obat WHERE id=?`, id,
	).Scan(&o.ID, &o.KodeObat, &o.NamaObat, &o.Kategori, &o.Satuan, &o.StokMinimum, &o.HargaBeli, &o.HargaJual, &o.SuhuSimpan, &o.CreatedAt, &o.UpdatedAt)
	return o, err
}

func (r *InventoriRepository) FindAllObat(ctx context.Context, search string, status string, limit, offset int) ([]models.Obat, int, error) {
	search = strings.TrimSpace(search)
	status = strings.TrimSpace(status)
	var total int
	countQ := `SELECT COUNT(*) FROM obat o LEFT JOIN inventori i ON i.obat_id = o.id`
	var countArgs []interface{}
	
	var whereClauses []string
	if search != "" {
		whereClauses = append(whereClauses, "o.nama_obat LIKE ?")
		countArgs = append(countArgs, "%"+search+"%")
	}
	switch status {
	case "Kritis":
		whereClauses = append(whereClauses, "i.status_stok IN ('habis', 'hampir_habis')")
	case "Kadaluarsa":
		whereClauses = append(whereClauses, "i.status_stok IN ('kadaluarsa', 'hampir_kadaluarsa')")
	}
	
	if len(whereClauses) > 0 {
		countQ += " WHERE " + strings.Join(whereClauses, " AND ")
	}
	r.db.QueryRowContext(ctx, countQ, countArgs...).Scan(&total)

	query := `SELECT o.id, COALESCE(o.kode_obat, CONCAT('OBT-', LPAD(o.id,3,'0'))), o.nama_obat, o.kategori, o.satuan, o.stok_minimum,
	                 COALESCE(o.harga_beli, 0), COALESCE(o.harga_jual, 0), COALESCE(o.suhu_simpan, 'Suhu Kamar (<25C)'),
	                 o.created_at, o.updated_at,
	                 COALESCE(i.jumlah_stok, 0) as jumlah_stok, i.tanggal_kadaluarsa, i.batch_number, COALESCE(i.status_stok, 'aman')
	          FROM obat o
	          LEFT JOIN inventori i ON i.obat_id = o.id`
	var args []interface{}
	
	if search != "" {
		args = append(args, "%"+search+"%")
	}
	
	if len(whereClauses) > 0 {
		query += " WHERE " + strings.Join(whereClauses, " AND ")
	}
	query += ` ORDER BY o.nama_obat ASC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.Obat
	for rows.Next() {
		o := models.Obat{}
		var tgl sql.NullTime
		var batch sql.NullString
		rows.Scan(&o.ID, &o.KodeObat, &o.NamaObat, &o.Kategori, &o.Satuan, &o.StokMinimum,
			&o.HargaBeli, &o.HargaJual, &o.SuhuSimpan, &o.CreatedAt, &o.UpdatedAt,
			&o.JumlahStok, &tgl, &batch, &o.StatusStok)
		if tgl.Valid {
			o.TanggalKadaluarsa = &tgl.Time
		}
		if batch.Valid {
			o.BatchNumber = &batch.String
		}
		o.BatasStokKritis = o.StokMinimum
		list = append(list, o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *InventoriRepository) UpdateObat(ctx context.Context, id int, nama, kategori, satuan string, stokMin *int, jumlahStok *int, tglKadaluarsa *time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentNama, currentKategori, currentSatuan string
	err = tx.QueryRowContext(ctx, `SELECT nama_obat, COALESCE(kategori, ''), satuan FROM obat WHERE id = ?`, id).Scan(&currentNama, &currentKategori, &currentSatuan)
	if err != nil {
		return err
	}

	finalNama := nama
	if finalNama == "" {
		finalNama = currentNama
	}
	finalKategori := kategori
	if finalKategori == "" {
		finalKategori = currentKategori
	}
	finalSatuan := satuan
	if finalSatuan == "" {
		finalSatuan = currentSatuan
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE obat SET nama_obat=?, kategori=?, satuan=?, stok_minimum=COALESCE(?, stok_minimum) WHERE id=?`,
		finalNama, finalKategori, finalSatuan, stokMin, id)
	if err != nil {
		return err
	}

	if jumlahStok != nil || tglKadaluarsa != nil {
		var exists int
		tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM inventori WHERE obat_id = ?`, id).Scan(&exists)
		if exists == 0 {
			stokVal := 0
			if jumlahStok != nil {
				stokVal = *jumlahStok
			}
			stokMinVal := 10
			if stokMin != nil {
				stokMinVal = *stokMin
			}
			statusStok := calculateStatusStok(stokVal, stokMinVal, tglKadaluarsa)
			_, err = tx.ExecContext(ctx,
				`INSERT INTO inventori (obat_id, jumlah_stok, tanggal_kadaluarsa, status_stok) VALUES (?,?,?,?)`,
				id, stokVal, tglKadaluarsa, statusStok)
		} else {
			var currentStok, currentStokMin int
			var currentTgl *time.Time
			tx.QueryRowContext(ctx, `SELECT jumlah_stok, tanggal_kadaluarsa FROM inventori WHERE obat_id = ?`, id).Scan(&currentStok, &currentTgl)
			tx.QueryRowContext(ctx, `SELECT stok_minimum FROM obat WHERE id = ?`, id).Scan(&currentStokMin)

			newStok := currentStok
			if jumlahStok != nil {
				newStok = *jumlahStok
			}

			newTgl := currentTgl
			if tglKadaluarsa != nil {
				newTgl = tglKadaluarsa
			}

			newStokMin := currentStokMin
			if stokMin != nil {
				newStokMin = *stokMin
			}

			statusStok := calculateStatusStok(newStok, newStokMin, newTgl)
			_, err = tx.ExecContext(ctx,
				`UPDATE inventori SET jumlah_stok = ?, tanggal_kadaluarsa = ?, status_stok = ? WHERE obat_id = ?`,
				newStok, newTgl, statusStok, id)
		}
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *InventoriRepository) UpdateObatMeta(ctx context.Context, id int, kodeObat, suhuSimpan *string, hargaBeli, hargaJual *float64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE obat SET
			kode_obat = COALESCE(NULLIF(?, ''), kode_obat),
			suhu_simpan = COALESCE(NULLIF(?, ''), suhu_simpan),
			harga_beli = COALESCE(?, harga_beli),
			harga_jual = COALESCE(?, harga_jual)
		WHERE id = ?
	`, kodeObat, suhuSimpan, hargaBeli, hargaJual, id)
	return err
}

func (r *InventoriRepository) DeleteObat(ctx context.Context, id int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Get inventori id
	var invID int
	err = tx.QueryRowContext(ctx, `SELECT id FROM inventori WHERE obat_id = ?`, id).Scan(&invID)
	if err == nil {
		// 2. Delete riwayat_stok referencing this inventory
		_, err = tx.ExecContext(ctx, `DELETE FROM riwayat_stok WHERE inventori_id = ?`, invID)
		if err != nil {
			return err
		}
		// 3. Delete inventori referencing the obat
		_, err = tx.ExecContext(ctx, `DELETE FROM inventori WHERE id = ?`, invID)
		if err != nil {
			return err
		}
	} else if err != sql.ErrNoRows {
		return err
	}

	// 4. Delete the obat
	_, err = tx.ExecContext(ctx, `DELETE FROM obat WHERE id = ?`, id)
	if err != nil {
		return err
	}

	return tx.Commit()
}


// --- Inventori ---

func (r *InventoriRepository) FindAllInventori(ctx context.Context, statusFilter string, limit, offset int) ([]models.Inventori, int, error) {
	var total int
	countQ := `SELECT COUNT(*) FROM inventori i JOIN obat o ON o.id = i.obat_id`
	countArgs := []interface{}{}
	if statusFilter != "" {
		countQ += ` WHERE i.status_stok = ?`
		countArgs = append(countArgs, statusFilter)
	}
	r.db.QueryRowContext(ctx, countQ, countArgs...).Scan(&total)

	query := `SELECT i.id, i.obat_id, i.jumlah_stok, i.tanggal_kadaluarsa, i.batch_number, i.status_stok, i.updated_at,
	                  o.nama_obat, o.kategori, o.satuan, o.stok_minimum
	           FROM inventori i JOIN obat o ON o.id = i.obat_id`
	args := []interface{}{}
	if statusFilter != "" {
		query += ` WHERE i.status_stok = ? ORDER BY o.nama_obat ASC LIMIT ? OFFSET ?`
		args = append(args, statusFilter, limit, offset)
	} else {
		query += ` ORDER BY o.nama_obat ASC LIMIT ? OFFSET ?`
		args = append(args, limit, offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.Inventori
	for rows.Next() {
		inv := models.Inventori{}
		var tgl *time.Time
		rows.Scan(&inv.ID, &inv.ObatID, &inv.JumlahStok, &tgl, &inv.BatchNumber, &inv.StatusStok, &inv.UpdatedAt,
			&inv.NamaObat, &inv.Kategori, &inv.Satuan, &inv.StokMinimum)
		inv.TanggalKadaluarsa = tgl
		list = append(list, inv)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *InventoriRepository) StokMasuk(ctx context.Context, inventoriID, bidanID, jumlah int, keterangan *string, tanggalKadaluarsa *time.Time, batchNumber *string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := r.StokMasukTx(ctx, tx, inventoriID, bidanID, jumlah, keterangan, tanggalKadaluarsa, batchNumber); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *InventoriRepository) StokMasukTx(ctx context.Context, tx *sql.Tx, inventoriID, bidanID, jumlah int, keterangan *string, tanggalKadaluarsa *time.Time, batchNumber *string) error {
	var currentStok int
	if err := tx.QueryRowContext(ctx, `SELECT jumlah_stok FROM inventori WHERE id = ? FOR UPDATE`, inventoriID).Scan(&currentStok); err != nil {
		return fmt.Errorf("inventory not found: %w", err)
	}

	// Update inventory
	updateQ := `UPDATE inventori SET jumlah_stok = jumlah_stok + ?`
	args := []interface{}{jumlah}

	if tanggalKadaluarsa != nil {
		updateQ += `, tanggal_kadaluarsa = ?`
		args = append(args, tanggalKadaluarsa)
	}
	if batchNumber != nil {
		updateQ += `, batch_number = ?`
		args = append(args, batchNumber)
	}
	updateQ += ` WHERE id = ?`
	args = append(args, inventoriID)

	_, err := tx.ExecContext(ctx, updateQ, args...)
	if err != nil {
		return err
	}

	// Insert history
	_, err = tx.ExecContext(ctx,
		`INSERT INTO riwayat_stok (inventori_id, bidan_id, jenis_transaksi, jumlah, keterangan) VALUES (?,?,'masuk',?,?)`,
		inventoriID, bidanID, jumlah, keterangan)
	if err != nil {
		return err
	}

	// Recalculate status
	return r.recalcStatusTx(ctx, tx, inventoriID)
}

func (r *InventoriRepository) StokKeluar(ctx context.Context, inventoriID, bidanID, jumlah int, keterangan *string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Check current stock
	var currentStok int
	err = tx.QueryRowContext(ctx, `SELECT jumlah_stok FROM inventori WHERE id = ? FOR UPDATE`, inventoriID).Scan(&currentStok)
	if err != nil {
		return fmt.Errorf("inventory not found: %w", err)
	}
	if currentStok < jumlah {
		return fmt.Errorf("stok tidak mencukupi (tersedia: %d, diminta: %d)", currentStok, jumlah)
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE inventori SET jumlah_stok = jumlah_stok - ? WHERE id = ?`,
		jumlah, inventoriID)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO riwayat_stok (inventori_id, bidan_id, jenis_transaksi, jumlah, keterangan) VALUES (?,?,'keluar',?,?)`,
		inventoriID, bidanID, jumlah, keterangan)
	if err != nil {
		return err
	}

	if err := r.recalcStatusTx(ctx, tx, inventoriID); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *InventoriRepository) GetRiwayat(ctx context.Context, limit, offset int) ([]models.RiwayatStok, int, error) {
	var total int
	r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM riwayat_stok`).Scan(&total)

	rows, err := r.db.QueryContext(ctx,
		`SELECT rs.id, rs.inventori_id, rs.bidan_id, rs.jenis_transaksi, rs.jumlah, rs.keterangan, rs.created_at,
		        o.nama_obat, b.nama_lengkap
		 FROM riwayat_stok rs
		 JOIN inventori i ON i.id = rs.inventori_id
		 JOIN obat o ON o.id = i.obat_id
		 JOIN bidan b ON b.id = rs.bidan_id
		 ORDER BY rs.created_at DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.RiwayatStok
	for rows.Next() {
		rs := models.RiwayatStok{}
		rows.Scan(&rs.ID, &rs.InventoriID, &rs.BidanID, &rs.JenisTransaksi, &rs.Jumlah, &rs.Keterangan, &rs.CreatedAt, &rs.NamaObat, &rs.NamaBidan)
		list = append(list, rs)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *InventoriRepository) CountCritical(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM inventori WHERE status_stok IN ('hampir_habis','habis','kadaluarsa','hampir_kadaluarsa')`).Scan(&count)
	return count, err
}

func (r *InventoriRepository) recalcStatusTx(ctx context.Context, tx *sql.Tx, inventoriID int) error {
	var jumlahStok, stokMin int
	var tanggalKadaluarsa *time.Time
	
	err := tx.QueryRowContext(ctx,
		`SELECT i.jumlah_stok, o.stok_minimum, i.tanggal_kadaluarsa
		 FROM inventori i JOIN obat o ON o.id = i.obat_id WHERE i.id = ?`, inventoriID,
	).Scan(&jumlahStok, &stokMin, &tanggalKadaluarsa)
	if err != nil {
		return err
	}

	status := calculateStatusStok(jumlahStok, stokMin, tanggalKadaluarsa)
	_, err = tx.ExecContext(ctx, `UPDATE inventori SET status_stok = ? WHERE id = ?`, status, inventoriID)
	return err
}

func calculateStatusStok(jumlahStok, stokMinimum int, tanggalKadaluarsa *time.Time) string {
	if jumlahStok == 0 {
		return "habis"
	}
	if tanggalKadaluarsa != nil {
		now := time.Now()
		if !tanggalKadaluarsa.After(now) {
			return "kadaluarsa"
		}
		if !tanggalKadaluarsa.After(now.AddDate(0, 0, 30)) {
			return "hampir_kadaluarsa"
		}
	}
	if jumlahStok <= stokMinimum {
		return "hampir_habis"
	}
	return "aman"
}

func (r *InventoriRepository) GetCriticalMedicines(ctx context.Context) ([]models.Inventori, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT i.id, i.obat_id, i.jumlah_stok, i.tanggal_kadaluarsa, i.batch_number, i.status_stok, i.updated_at,
		        o.nama_obat, o.kategori, o.satuan, o.stok_minimum
		 FROM inventori i
		 JOIN obat o ON o.id = i.obat_id
		 WHERE i.status_stok IN ('habis', 'hampir_habis', 'hampir_kadaluarsa', 'kadaluarsa')
		 ORDER BY CASE i.status_stok
		 	WHEN 'kadaluarsa' THEN 1
		 	WHEN 'habis' THEN 2
		 	WHEN 'hampir_kadaluarsa' THEN 3
		 	WHEN 'hampir_habis' THEN 4
		 	ELSE 5
		 END ASC, o.nama_obat ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Inventori{}
	for rows.Next() {
		inv := models.Inventori{}
		var tgl *time.Time
		err := rows.Scan(&inv.ID, &inv.ObatID, &inv.JumlahStok, &tgl, &inv.BatchNumber, &inv.StatusStok, &inv.UpdatedAt,
			&inv.NamaObat, &inv.Kategori, &inv.Satuan, &inv.StokMinimum)
		if err != nil {
			return nil, err
		}
		inv.TanggalKadaluarsa = tgl

		// Re-validate true status against actual current time to prevent false alarms
		if tgl != nil {
			now := time.Now()
			if tgl.Before(now) {
				inv.StatusStok = "kadaluarsa"
			} else if !tgl.After(now.AddDate(0, 0, 90)) {
				inv.StatusStok = "hampir_kadaluarsa"
			} else {
				if inv.JumlahStok == 0 {
					inv.StatusStok = "habis"
				} else if inv.JumlahStok <= inv.StokMinimum {
					inv.StatusStok = "hampir_habis"
				} else {
					// Drug is valid and stock is healthy, skip from critical notification list
					continue
				}
			}
		}

		list = append(list, inv)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *InventoriRepository) GetStockStatusSummary(ctx context.Context) (map[string]int, error) {
	summary := map[string]int{
		"aman":              0,
		"hampir_habis":      0,
		"habis":             0,
		"hampir_kadaluarsa": 0,
		"kadaluarsa":        0,
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT status_stok, COUNT(*) FROM inventori GROUP BY status_stok`,
	)
	if err != nil {
		return nil, fmt.Errorf("get stock status summary query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		summary[status] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("stock status summary rows error: %w", err)
	}

	return summary, nil
}



package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"ic-plus-backend/models"
)

type AntrianRepository struct {
	db *sql.DB
}

func NewAntrianRepository(db *sql.DB) *AntrianRepository {
	return &AntrianRepository{db: db}
}

func (r *AntrianRepository) CountToday(ctx context.Context, dateStr string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM antrian WHERE tanggal_kunjungan = ?`, dateStr).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count today antrian: %w", err)
	}
	return count, nil
}

func (r *AntrianRepository) Create(ctx context.Context, pasienID int, tanggal time.Time, noAntrian, keluhan string, isCito bool, prioritasAlasan *string) (*models.Antrian, error) {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO antrian (pasien_id, tanggal_kunjungan, no_antrian, keluhan, is_cito, prioritas_alasan) VALUES (?, ?, ?, ?, ?, ?)`,
		pasienID, tanggal, noAntrian, keluhan, isCito, prioritasAlasan,
	)
	if err != nil {
		return nil, fmt.Errorf("create antrian: %w", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, int(id))
}

func (r *AntrianRepository) FindByPasienID(ctx context.Context, pasienID, limit, offset int) ([]models.Antrian, int, error) {
	var total int
	r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM antrian WHERE pasien_id=?`, pasienID).Scan(&total)

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, pasien_id, tanggal_kunjungan, no_antrian, keluhan, status, is_cito, prioritas_alasan, is_called, waktu_panggil, panggilan_ke, ruang_panggil, created_at, updated_at
		 FROM antrian WHERE pasien_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		pasienID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.Antrian
	for rows.Next() {
		a := models.Antrian{}
		var tgl time.Time
		var isCalled sql.NullBool
		var waktuPanggil sql.NullTime
		var panggilanKe sql.NullInt32
		var ruangPanggil, prioritasAlasan sql.NullString
		rows.Scan(&a.ID, &a.PasienID, &tgl, &a.NoAntrian, &a.Keluhan, &a.Status, &a.IsCito, &prioritasAlasan, &isCalled, &waktuPanggil, &panggilanKe, &ruangPanggil, &a.CreatedAt, &a.UpdatedAt)
		a.TanggalKunjungan = models.DateOnly{Time: tgl}
		if prioritasAlasan.Valid { a.PrioritasAlasan = &prioritasAlasan.String }
		if isCalled.Valid { a.IsCalled = isCalled.Bool }
		if waktuPanggil.Valid { a.WaktuPanggil = &waktuPanggil.Time }
		if panggilanKe.Valid { a.PanggilanKe = int(panggilanKe.Int32) }
		if ruangPanggil.Valid { a.RuangPanggil = ruangPanggil.String } else { a.RuangPanggil = "Ruang Periksa Bidan" }
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *AntrianRepository) FindByID(ctx context.Context, id int) (*models.Antrian, error) {
	a := &models.Antrian{}
	var tgl time.Time
	var golDarah, alamat, noWa, jenisKelamin, noRM, nik, katPasien, ruangPanggil, prioritasAlasan, riwayatAlergi sql.NullString
	var isHamil, isCalled sql.NullBool
	var waktuPanggil sql.NullTime
	var panggilanKe sql.NullInt32
	err := r.db.QueryRowContext(ctx,
		`SELECT a.id, a.pasien_id, a.tanggal_kunjungan, a.no_antrian, a.keluhan, a.status,
		        a.is_cito, a.prioritas_alasan, a.is_called, a.waktu_panggil, a.panggilan_ke, a.ruang_panggil, a.created_at, a.updated_at,
		        p.nama_lengkap, p.no_rm, p.nik, p.kategori_pasien, p.golongan_darah, p.riwayat_alergi, p.alamat, p.no_wa, p.jenis_kelamin,
		        TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()) as umur, p.is_hamil
		 FROM antrian a JOIN pasien p ON p.id=a.pasien_id WHERE a.id=?`, id,
	).Scan(&a.ID, &a.PasienID, &tgl, &a.NoAntrian, &a.Keluhan, &a.Status,
		&a.IsCito, &prioritasAlasan, &isCalled, &waktuPanggil, &panggilanKe, &ruangPanggil, &a.CreatedAt, &a.UpdatedAt,
		&a.NamaPasien, &noRM, &nik, &katPasien, &golDarah, &riwayatAlergi, &alamat, &noWa, &jenisKelamin, &a.Umur, &isHamil)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	a.TanggalKunjungan = models.DateOnly{Time: tgl}
	if prioritasAlasan.Valid { a.PrioritasAlasan = &prioritasAlasan.String }
	if isCalled.Valid { a.IsCalled = isCalled.Bool }
	if waktuPanggil.Valid { a.WaktuPanggil = &waktuPanggil.Time }
	if panggilanKe.Valid { a.PanggilanKe = int(panggilanKe.Int32) }
	if ruangPanggil.Valid { a.RuangPanggil = ruangPanggil.String } else { a.RuangPanggil = "Ruang Periksa Bidan" }
	if noRM.Valid { a.NoRM = noRM.String }
	if nik.Valid { a.NIK = nik.String }
	if katPasien.Valid { a.KategoriPasien = katPasien.String } else { a.KategoriPasien = "umum" }
	if golDarah.Valid { a.GolonganDarah = golDarah.String }
	if riwayatAlergi.Valid { a.RiwayatAlergi = riwayatAlergi.String } else { a.RiwayatAlergi = "Tidak ada" }
	if alamat.Valid { a.Alamat = alamat.String }
	if noWa.Valid { a.NoWa = noWa.String }
	if jenisKelamin.Valid { a.JenisKelamin = jenisKelamin.String }
	if isHamil.Valid { a.IsHamil = isHamil.Bool }
	return a, nil
}

func (r *AntrianRepository) FindByDateAndStatus(ctx context.Context, dateStr string, status string, limit, offset int) ([]models.Antrian, int, error) {
	var total int
	if status != "" {
		r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM antrian WHERE tanggal_kunjungan=? AND status=?`, dateStr, status).Scan(&total)
	} else {
		r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM antrian WHERE tanggal_kunjungan=?`, dateStr).Scan(&total)
	}

	var query string
	var args []interface{}
	if status != "" {
		query = `SELECT a.id, a.pasien_id, a.tanggal_kunjungan, a.no_antrian, a.keluhan, a.status,
		         a.is_cito, a.prioritas_alasan, a.is_called, a.waktu_panggil, a.panggilan_ke, a.ruang_panggil, a.created_at, a.updated_at,
		         p.nama_lengkap, p.no_rm, TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()) as umur, p.riwayat_alergi
		         FROM antrian a JOIN pasien p ON p.id=a.pasien_id
		         WHERE a.tanggal_kunjungan=? AND a.status=? ORDER BY a.is_cito DESC, a.no_antrian ASC LIMIT ? OFFSET ?`
		args = []interface{}{dateStr, status, limit, offset}
	} else {
		query = `SELECT a.id, a.pasien_id, a.tanggal_kunjungan, a.no_antrian, a.keluhan, a.status,
		         a.is_cito, a.prioritas_alasan, a.is_called, a.waktu_panggil, a.panggilan_ke, a.ruang_panggil, a.created_at, a.updated_at,
		         p.nama_lengkap, p.no_rm, TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()) as umur, p.riwayat_alergi
		         FROM antrian a JOIN pasien p ON p.id=a.pasien_id
		         WHERE a.tanggal_kunjungan=? ORDER BY a.is_cito DESC, a.no_antrian ASC LIMIT ? OFFSET ?`
		args = []interface{}{dateStr, limit, offset}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.Antrian
	for rows.Next() {
		a := models.Antrian{}
		var tgl time.Time
		var isCalled sql.NullBool
		var waktuPanggil sql.NullTime
		var panggilanKe sql.NullInt32
		var ruangPanggil, noRM, prioritasAlasan, riwayatAlergi sql.NullString
		rows.Scan(&a.ID, &a.PasienID, &tgl, &a.NoAntrian, &a.Keluhan, &a.Status,
			&a.IsCito, &prioritasAlasan, &isCalled, &waktuPanggil, &panggilanKe, &ruangPanggil, &a.CreatedAt, &a.UpdatedAt,
			&a.NamaPasien, &noRM, &a.Umur, &riwayatAlergi)
		a.TanggalKunjungan = models.DateOnly{Time: tgl}
		if prioritasAlasan.Valid { a.PrioritasAlasan = &prioritasAlasan.String }
		if isCalled.Valid { a.IsCalled = isCalled.Bool }
		if waktuPanggil.Valid { a.WaktuPanggil = &waktuPanggil.Time }
		if panggilanKe.Valid { a.PanggilanKe = int(panggilanKe.Int32) }
		if ruangPanggil.Valid { a.RuangPanggil = ruangPanggil.String } else { a.RuangPanggil = "Ruang Periksa Bidan" }
		if noRM.Valid { a.NoRM = noRM.String }
		if riwayatAlergi.Valid { a.RiwayatAlergi = riwayatAlergi.String } else { a.RiwayatAlergi = "Tidak ada" }
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *AntrianRepository) UpdateStatus(ctx context.Context, id int, status string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE antrian SET status=? WHERE id=?`, status, id)
	return err
}

func (r *AntrianRepository) UpdateStatusTx(ctx context.Context, tx *sql.Tx, id int, status string) error {
	_, err := tx.ExecContext(ctx, `UPDATE antrian SET status=? WHERE id=?`, status, id)
	return err
}

func (r *AntrianRepository) Panggil(ctx context.Context, id int, ruang string) (*models.Antrian, error) {
	if ruang == "" {
		ruang = "Ruang Periksa Bidan"
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE antrian SET is_called=1, waktu_panggil=NOW(), panggilan_ke=panggilan_ke+1, ruang_panggil=? WHERE id=?`,
		ruang, id,
	)
	if err != nil {
		return nil, fmt.Errorf("panggil antrian: %w", err)
	}
	return r.FindByID(ctx, id)
}

func (r *AntrianRepository) GetDisplayData(ctx context.Context, dateStr string) (currentCalled *models.Antrian, upcoming []models.Antrian, total, waiting, done int, err error) {
	total, waiting, done, err = r.GetDashboardStats(ctx, dateStr)
	if err != nil {
		return nil, nil, 0, 0, 0, err
	}

	// 1. Find currently called (prioritise status = 'menunggu' with is_called = 1)
	var calledID sql.NullInt32
	err = r.db.QueryRowContext(ctx,
		`SELECT id FROM antrian WHERE tanggal_kunjungan=? AND is_called=1 AND status='menunggu' ORDER BY waktu_panggil DESC LIMIT 1`,
		dateStr,
	).Scan(&calledID)
	if err != nil && err != sql.ErrNoRows {
		return nil, nil, 0, 0, 0, fmt.Errorf("get current called: %w", err)
	}

	// If none waiting but was called today, fallback to latest called
	if !calledID.Valid {
		_ = r.db.QueryRowContext(ctx,
			`SELECT id FROM antrian WHERE tanggal_kunjungan=? AND is_called=1 ORDER BY waktu_panggil DESC LIMIT 1`,
			dateStr,
		).Scan(&calledID)
	}

	if calledID.Valid {
		currentCalled, _ = r.FindByID(ctx, int(calledID.Int32))
	}

	// 2. Find upcoming waiting antrian
	var rows *sql.Rows
	if currentCalled != nil {
		rows, err = r.db.QueryContext(ctx,
			`SELECT id FROM antrian WHERE tanggal_kunjungan=? AND status='menunggu' AND id != ? ORDER BY is_cito DESC, no_antrian ASC LIMIT 20`,
			dateStr, currentCalled.ID,
		)
	} else {
		rows, err = r.db.QueryContext(ctx,
			`SELECT id FROM antrian WHERE tanggal_kunjungan=? AND status='menunggu' ORDER BY is_cito DESC, no_antrian ASC LIMIT 20`,
			dateStr,
		)
	}
	if err != nil {
		return currentCalled, nil, total, waiting, done, fmt.Errorf("get upcoming: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var upID int
		if err := rows.Scan(&upID); err == nil {
			if upItem, err := r.FindByID(ctx, upID); err == nil && upItem != nil {
				upcoming = append(upcoming, *upItem)
			}
		}
	}

	return currentCalled, upcoming, total, waiting, done, nil
}

func (r *AntrianRepository) GetDashboardStats(ctx context.Context, dateStr string) (total, waiting, done int, err error) {
	err = r.db.QueryRowContext(ctx,
		`SELECT 
			COUNT(*), 
			COALESCE(SUM(CASE WHEN status='menunggu' THEN 1 ELSE 0 END), 0), 
			COALESCE(SUM(CASE WHEN status='selesai' THEN 1 ELSE 0 END), 0)
		 FROM antrian WHERE tanggal_kunjungan=?`, dateStr,
	).Scan(&total, &waiting, &done)
	return
}

func (r *AntrianRepository) GetWeeklyVisitCounts(ctx context.Context, days int) ([]models.WeeklyVisit, error) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)

	counts := make(map[string]int)
	order := make([]string, days)
	for i := 0; i < days; i++ {
		d := now.AddDate(0, 0, -i)
		dateStr := d.Format("2006-01-02")
		counts[dateStr] = 0
		order[days-1-i] = dateStr
	}

	startDate := order[0]
	rows, err := r.db.QueryContext(ctx,
		`SELECT tanggal_kunjungan, COUNT(*) as jumlah
		 FROM antrian
		 WHERE tanggal_kunjungan >= ?
		 GROUP BY tanggal_kunjungan`, startDate,
	)
	if err != nil {
		return nil, fmt.Errorf("get weekly visit counts query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var tgl time.Time
		var count int
		if err := rows.Scan(&tgl, &count); err != nil {
			return nil, fmt.Errorf("scan weekly visit count: %w", err)
		}
		dateStr := tgl.Format("2006-01-02")
		if _, exists := counts[dateStr]; exists {
			counts[dateStr] = count
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("weekly visit rows error: %w", err)
	}

	hariIndo := map[time.Weekday]string{
		time.Monday:    "Sen",
		time.Tuesday:   "Sel",
		time.Wednesday: "Rab",
		time.Thursday:  "Kam",
		time.Friday:    "Jum",
		time.Saturday:  "Sab",
		time.Sunday:    "Min",
	}

	result := make([]models.WeeklyVisit, days)
	for i, dateStr := range order {
		t, _ := time.Parse("2006-01-02", dateStr)
		result[i] = models.WeeklyVisit{
			Tanggal: dateStr,
			Hari:    hariIndo[t.Weekday()],
			Jumlah:  counts[dateStr],
		}
	}

	return result, nil
}

package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"ic-plus-backend/models"
)

type JadwalPraktikRepo interface {
	GetWeekly(ctx context.Context) ([]models.JadwalPraktik, error)
	UpsertWeekly(ctx context.Context, items []models.JadwalPraktik) error
	GetByHari(ctx context.Context, hari string) (*models.JadwalPraktik, error)
	GetHolidays(ctx context.Context) ([]models.HariLibur, error)
	GetHolidayByDate(ctx context.Context, tanggal string) (*models.HariLibur, error)
	CreateHoliday(ctx context.Context, tanggal, keterangan string) (*models.HariLibur, error)
	DeleteHoliday(ctx context.Context, id int) error
}

type JadwalPraktikRepository struct {
	db *sql.DB
}

func NewJadwalPraktikRepository(db *sql.DB) *JadwalPraktikRepository {
	return &JadwalPraktikRepository{db: db}
}

func (r *JadwalPraktikRepository) GetWeekly(ctx context.Context) ([]models.JadwalPraktik, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, hari, day_order, is_open, jam_buka, jam_tutup,
		       ada_istirahat, jam_istirahat_mulai, jam_istirahat_selesai,
		       kuota, estimasi_menit, updated_at
		FROM jadwal_praktik
		ORDER BY day_order ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query jadwal_praktik: %w", err)
	}
	defer rows.Close()

	var list []models.JadwalPraktik
	for rows.Next() {
		var j models.JadwalPraktik
		if err := rows.Scan(
			&j.ID, &j.Hari, &j.DayOrder, &j.IsOpen, &j.JamBuka, &j.JamTutup,
			&j.AdaIstirahat, &j.JamIstirahatMulai, &j.JamIstirahatSelesai,
			&j.Kuota, &j.EstimasiMenit, &j.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan jadwal_praktik: %w", err)
		}
		list = append(list, j)
	}
	return list, rows.Err()
}

func (r *JadwalPraktikRepository) GetByHari(ctx context.Context, hari string) (*models.JadwalPraktik, error) {
	var j models.JadwalPraktik
	err := r.db.QueryRowContext(ctx, `
		SELECT id, hari, day_order, is_open, jam_buka, jam_tutup,
		       ada_istirahat, jam_istirahat_mulai, jam_istirahat_selesai,
		       kuota, estimasi_menit, updated_at
		FROM jadwal_praktik WHERE hari = ? LIMIT 1
	`, hari).Scan(
		&j.ID, &j.Hari, &j.DayOrder, &j.IsOpen, &j.JamBuka, &j.JamTutup,
		&j.AdaIstirahat, &j.JamIstirahatMulai, &j.JamIstirahatSelesai,
		&j.Kuota, &j.EstimasiMenit, &j.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &j, nil
}

func (r *JadwalPraktikRepository) UpsertWeekly(ctx context.Context, items []models.JadwalPraktik) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for idx, item := range items {
		order := item.DayOrder
		if order == 0 {
			order = idx + 1
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO jadwal_praktik (
				hari, day_order, is_open, jam_buka, jam_tutup,
				ada_istirahat, jam_istirahat_mulai, jam_istirahat_selesai,
				kuota, estimasi_menit
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE
				is_open = VALUES(is_open),
				jam_buka = VALUES(jam_buka),
				jam_tutup = VALUES(jam_tutup),
				ada_istirahat = VALUES(ada_istirahat),
				jam_istirahat_mulai = VALUES(jam_istirahat_mulai),
				jam_istirahat_selesai = VALUES(jam_istirahat_selesai),
				kuota = VALUES(kuota),
				estimasi_menit = VALUES(estimasi_menit)
		`, item.Hari, order, item.IsOpen, item.JamBuka, item.JamTutup,
			item.AdaIstirahat, item.JamIstirahatMulai, item.JamIstirahatSelesai,
			item.Kuota, item.EstimasiMenit)
		if err != nil {
			return fmt.Errorf("upsert jadwal %s: %w", item.Hari, err)
		}
	}
	return tx.Commit()
}

func (r *JadwalPraktikRepository) GetHolidays(ctx context.Context) ([]models.HariLibur, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, DATE_FORMAT(tanggal, '%Y-%m-%d'), keterangan, created_at
		FROM hari_libur
		ORDER BY tanggal ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query hari_libur: %w", err)
	}
	defer rows.Close()

	var list []models.HariLibur
	for rows.Next() {
		var h models.HariLibur
		if err := rows.Scan(&h.ID, &h.Tanggal, &h.Keterangan, &h.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan hari_libur: %w", err)
		}
		list = append(list, h)
	}
	return list, rows.Err()
}

func (r *JadwalPraktikRepository) GetHolidayByDate(ctx context.Context, tanggal string) (*models.HariLibur, error) {
	var h models.HariLibur
	err := r.db.QueryRowContext(ctx, `
		SELECT id, DATE_FORMAT(tanggal, '%Y-%m-%d'), keterangan, created_at
		FROM hari_libur WHERE tanggal = ? LIMIT 1
	`, tanggal).Scan(&h.ID, &h.Tanggal, &h.Keterangan, &h.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &h, nil
}

func (r *JadwalPraktikRepository) CreateHoliday(ctx context.Context, tanggal, keterangan string) (*models.HariLibur, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO hari_libur (tanggal, keterangan) VALUES (?, ?)
		ON DUPLICATE KEY UPDATE keterangan = VALUES(keterangan)
	`, tanggal, keterangan)
	if err != nil {
		return nil, fmt.Errorf("insert hari_libur: %w", err)
	}
	id, _ := res.LastInsertId()
	return &models.HariLibur{
		ID:         int(id),
		Tanggal:    tanggal,
		Keterangan: keterangan,
	}, nil
}

func (r *JadwalPraktikRepository) DeleteHoliday(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM hari_libur WHERE id = ?`, id)
	return err
}

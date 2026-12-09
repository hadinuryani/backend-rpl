package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/models"
)

type SuratMedisRepository struct {
	db *sql.DB
}

func NewSuratMedisRepository(db *sql.DB) *SuratMedisRepository {
	return &SuratMedisRepository{db: db}
}

// GenerateNomorSurat generates a unique serial clinic letter number
// format: {counter:03d}/{JENIS}/{KLINIK}/{ROMAN_MONTH}/{YEAR}
// e.g. 001/SKH/IC-PLUS/X/2026
func (r *SuratMedisRepository) GenerateNomorSurat(ctx context.Context, jenis string) (string, error) {
	now := time.Now()
	year := now.Year()
	month := now.Month()

	romanMonths := []string{"", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"}
	romanMonth := romanMonths[month]
	jenisCode := strings.ToUpper(jenis)

	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM surat_medis WHERE YEAR(tanggal_surat) = ? AND jenis_surat = ?`,
		year, jenis,
	).Scan(&count)
	if err != nil {
		return "", err
	}

	serial := count + 1
	return fmt.Sprintf("%03d/%s/IC-PLUS/%s/%d", serial, jenisCode, romanMonth, year), nil
}

func (r *SuratMedisRepository) Create(ctx context.Context, s *models.SuratMedis) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx surat_medis: %w", err)
	}
	defer tx.Rollback()

	if s.NomorSurat == "" {
		now := time.Now()
		year := now.Year()
		month := now.Month()
		romanMonths := []string{"", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"}
		romanMonth := romanMonths[month]
		jenisCode := strings.ToUpper(s.JenisSurat)

		yearStart := fmt.Sprintf("%d-01-01", year)
		yearEnd := fmt.Sprintf("%d-01-01", year+1)
		var count int
		err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM surat_medis WHERE tanggal_surat >= ? AND tanggal_surat < ? AND jenis_surat = ? FOR UPDATE`,
			yearStart, yearEnd, s.JenisSurat,
		).Scan(&count)
		if err != nil {
			return 0, err
		}
		s.NomorSurat = fmt.Sprintf("%03d/%s/IC-PLUS/%s/%d", count+1, jenisCode, romanMonth, year)
	}

	res, err := tx.ExecContext(ctx,
		`INSERT INTO surat_medis (nomor_surat, jenis_surat, pasien_id, bidan_id, rekam_medis_id, tanggal_surat, keperluan, isi_surat)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		s.NomorSurat, s.JenisSurat, s.PasienID, s.BidanID, s.RekamMedisID, s.TanggalSurat, s.Keperluan, s.IsiSurat,
	)
	if err != nil {
		return 0, fmt.Errorf("insert surat_medis: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit surat_medis: %w", err)
	}
	s.ID = int(id)
	return int(id), nil
}

func (r *SuratMedisRepository) FindByID(ctx context.Context, id int) (*models.SuratMedis, error) {
	s := &models.SuratMedis{}
	var tglSurat, tglLahir []byte

	err := r.db.QueryRowContext(ctx,
		`SELECT sm.id, sm.nomor_surat, sm.jenis_surat, sm.pasien_id, sm.bidan_id, sm.rekam_medis_id,
		        sm.tanggal_surat, sm.keperluan, sm.isi_surat, sm.created_at, sm.updated_at,
		        p.nama_lengkap, p.tanggal_lahir, TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()),
		        p.alamat, p.no_wa, p.jenis_kelamin, p.golongan_darah,
		        b.nama_lengkap, b.no_str
		 FROM surat_medis sm
		 JOIN pasien p ON p.id = sm.pasien_id
		 JOIN bidan b ON b.id = sm.bidan_id
		 WHERE sm.id = ?`, id,
	).Scan(
		&s.ID, &s.NomorSurat, &s.JenisSurat, &s.PasienID, &s.BidanID, &s.RekamMedisID,
		&tglSurat, &s.Keperluan, &s.IsiSurat, &s.CreatedAt, &s.UpdatedAt,
		&s.NamaPasien, &tglLahir, &s.UmurPasien,
		&s.AlamatPasien, &s.NoWAPasien, &s.JenisKelaminPasien, &s.GolonganDarah,
		&s.NamaBidan, &s.NoSTRBidan,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("find surat_medis: %w", err)
	}

	if len(tglSurat) > 0 {
		s.TanggalSurat = string(tglSurat)
	}
	if len(tglLahir) > 0 {
		s.TanggalLahirPasien = string(tglLahir)
	}

	return s, nil
}

func (r *SuratMedisRepository) FindByPasienID(ctx context.Context, pasienID int) ([]models.SuratMedis, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT sm.id, sm.nomor_surat, sm.jenis_surat, sm.pasien_id, sm.bidan_id, sm.rekam_medis_id,
		        sm.tanggal_surat, sm.keperluan, sm.isi_surat, sm.created_at, sm.updated_at,
		        p.nama_lengkap, p.tanggal_lahir, TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()),
		        p.alamat, p.no_wa, p.jenis_kelamin, p.golongan_darah,
		        b.nama_lengkap, b.no_str
		 FROM surat_medis sm
		 JOIN pasien p ON p.id = sm.pasien_id
		 JOIN bidan b ON b.id = sm.bidan_id
		 WHERE sm.pasien_id = ?
		 ORDER BY sm.created_at DESC`, pasienID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.SuratMedis
	for rows.Next() {
		var s models.SuratMedis
		var tglSurat, tglLahir []byte
		err := rows.Scan(
			&s.ID, &s.NomorSurat, &s.JenisSurat, &s.PasienID, &s.BidanID, &s.RekamMedisID,
			&tglSurat, &s.Keperluan, &s.IsiSurat, &s.CreatedAt, &s.UpdatedAt,
			&s.NamaPasien, &tglLahir, &s.UmurPasien,
			&s.AlamatPasien, &s.NoWAPasien, &s.JenisKelaminPasien, &s.GolonganDarah,
			&s.NamaBidan, &s.NoSTRBidan,
		)
		if err != nil {
			return nil, err
		}
		if len(tglSurat) > 0 {
			s.TanggalSurat = string(tglSurat)
		}
		if len(tglLahir) > 0 {
			s.TanggalLahirPasien = string(tglLahir)
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func (r *SuratMedisRepository) FindAll(ctx context.Context, jenis string, search string, limit, offset int) ([]models.SuratMedis, int, error) {
	jenis = strings.TrimSpace(jenis)
	search = strings.TrimSpace(search)
	where := []string{"1=1"}
	args := []interface{}{}

	if jenis != "" {
		where = append(where, "sm.jenis_surat = ?")
		args = append(args, jenis)
	}
	if search != "" {
		where = append(where, "(p.nama_lengkap LIKE ? OR sm.nomor_surat LIKE ? OR sm.keperluan LIKE ?)")
		args = append(args, "%"+search+"%", search+"%", "%"+search+"%")
	}

	whereClause := strings.Join(where, " AND ")

	var total int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM surat_medis sm JOIN pasien p ON p.id = sm.pasien_id WHERE %s`, whereClause)
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT sm.id, sm.nomor_surat, sm.jenis_surat, sm.pasien_id, sm.bidan_id, sm.rekam_medis_id,
		       sm.tanggal_surat, sm.keperluan, sm.isi_surat, sm.created_at, sm.updated_at,
		       p.nama_lengkap, p.tanggal_lahir, TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()),
		       p.alamat, p.no_wa, p.jenis_kelamin, p.golongan_darah,
		       b.nama_lengkap, b.no_str
		FROM surat_medis sm
		JOIN pasien p ON p.id = sm.pasien_id
		JOIN bidan b ON b.id = sm.bidan_id
		WHERE %s
		ORDER BY sm.created_at DESC LIMIT ? OFFSET ?`, whereClause)

	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.SuratMedis
	for rows.Next() {
		var s models.SuratMedis
		var tglSurat, tglLahir []byte
		err := rows.Scan(
			&s.ID, &s.NomorSurat, &s.JenisSurat, &s.PasienID, &s.BidanID, &s.RekamMedisID,
			&tglSurat, &s.Keperluan, &s.IsiSurat, &s.CreatedAt, &s.UpdatedAt,
			&s.NamaPasien, &tglLahir, &s.UmurPasien,
			&s.AlamatPasien, &s.NoWAPasien, &s.JenisKelaminPasien, &s.GolonganDarah,
			&s.NamaBidan, &s.NoSTRBidan,
		)
		if err != nil {
			return nil, 0, err
		}
		if len(tglSurat) > 0 {
			s.TanggalSurat = string(tglSurat)
		}
		if len(tglLahir) > 0 {
			s.TanggalLahirPasien = string(tglLahir)
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *SuratMedisRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM surat_medis WHERE id = ?`, id)
	return err
}

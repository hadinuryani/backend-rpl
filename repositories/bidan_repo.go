package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"ic-plus-backend/models"
)

// BidanRepository handles database operations for the bidan table.
type BidanRepository struct {
	db *sql.DB
}

// NewBidanRepository creates a new BidanRepository instance.
func NewBidanRepository(db *sql.DB) *BidanRepository {
	return &BidanRepository{db: db}
}

// FindBidanIDByUserID returns the bidan.id for a given user_id.
func (r *BidanRepository) FindBidanIDByUserID(ctx context.Context, userID int) (int, error) {
	var bidanID int
	err := r.db.QueryRowContext(ctx, `SELECT id FROM bidan WHERE user_id = ?`, userID).Scan(&bidanID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("bidan tidak ditemukan untuk user_id %d", userID)
		}
		return 0, fmt.Errorf("query bidan: %w", err)
	}
	return bidanID, nil
}

// GetProfileByUserID returns full midwife profile including email.
func (r *BidanRepository) GetProfileByUserID(ctx context.Context, userID int) (*models.Bidan, error) {
	var b models.Bidan
	var nik, noStr, sipb, noIbi, faskes, pendidikan, institusi, thnLulus, peng, spes, noWa, telDar, alamat, kota, jamOp, bio, foto sql.NullString

	err := r.db.QueryRowContext(ctx, `
		SELECT b.id, b.user_id, b.nama_lengkap, b.nik, b.no_str, b.sipb, b.no_ibi, b.faskes_code,
		       b.pendidikan, b.institusi, b.tahun_lulus, b.pengalaman_tahun, b.spesialisasi,
		       b.no_wa, b.no_telepon_darurat, b.alamat_praktik, b.kota, b.jam_operasional,
		       b.bio, b.foto_profil, COALESCE(u.email, ''), b.created_at
		FROM bidan b
		LEFT JOIN users u ON u.id = b.user_id
		WHERE b.user_id = ? LIMIT 1
	`, userID).Scan(
		&b.ID, &b.UserID, &b.NamaLengkap, &nik, &noStr, &sipb, &noIbi, &faskes,
		&pendidikan, &institusi, &thnLulus, &peng, &spes,
		&noWa, &telDar, &alamat, &kota, &jamOp,
		&bio, &foto, &b.Email, &b.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get bidan profile: %w", err)
	}

	assignNull := func(ns sql.NullString, dst **string) {
		if ns.Valid {
			v := ns.String
			*dst = &v
		}
	}
	assignNull(nik, &b.NIK)
	assignNull(noStr, &b.NoSTR)
	assignNull(sipb, &b.SIPB)
	assignNull(noIbi, &b.NoIBI)
	assignNull(faskes, &b.FaskesCode)
	assignNull(pendidikan, &b.Pendidikan)
	assignNull(institusi, &b.Institusi)
	assignNull(thnLulus, &b.TahunLulus)
	assignNull(peng, &b.PengalamanTahun)
	assignNull(spes, &b.Spesialisasi)
	assignNull(noWa, &b.NoWa)
	assignNull(telDar, &b.NoTeleponDarurat)
	assignNull(alamat, &b.AlamatPraktik)
	assignNull(kota, &b.Kota)
	assignNull(jamOp, &b.JamOperasional)
	assignNull(bio, &b.Bio)
	assignNull(foto, &b.FotoProfil)

	return &b, nil
}

// UpdateProfileByUserID updates the midwife's profile details.
func (r *BidanRepository) UpdateProfileByUserID(ctx context.Context, userID int, b models.Bidan) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE bidan SET
			nama_lengkap = ?, nik = ?, no_str = ?, sipb = ?, no_ibi = ?, faskes_code = ?,
			pendidikan = ?, institusi = ?, tahun_lulus = ?, pengalaman_tahun = ?, spesialisasi = ?,
			no_wa = ?, no_telepon_darurat = ?, alamat_praktik = ?, kota = ?, jam_operasional = ?,
			bio = ?
		WHERE user_id = ?
	`, b.NamaLengkap, b.NIK, b.NoSTR, b.SIPB, b.NoIBI, b.FaskesCode,
		b.Pendidikan, b.Institusi, b.TahunLulus, b.PengalamanTahun, b.Spesialisasi,
		b.NoWa, b.NoTeleponDarurat, b.AlamatPraktik, b.Kota, b.JamOperasional,
		b.Bio, userID)
	if err != nil {
		return fmt.Errorf("update bidan profile: %w", err)
	}
	return nil
}

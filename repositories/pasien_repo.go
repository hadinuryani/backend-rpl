package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/models"
)

// PasienRepository handles database operations for the pasien table.
type PasienRepository struct {
	db *sql.DB
}

// NewPasienRepository creates a new PasienRepository instance.
func NewPasienRepository(db *sql.DB) *PasienRepository {
	return &PasienRepository{db: db}
}

// Create inserts a new patient record.
func (r *PasienRepository) Create(ctx context.Context, userID int, nama string, tglLahir time.Time, jenisKelamin, alamat, noWa string, golDarah *string) (*models.Pasien, error) {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO pasien (user_id, nama_lengkap, tanggal_lahir, jenis_kelamin, alamat, no_wa, golongan_darah)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, nama, tglLahir, jenisKelamin, alamat, noWa, golDarah,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create pasien: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get insert id: %w", err)
	}

	// Auto-generate standard No. RM if not set
	noRM := fmt.Sprintf("RM-%05d", id)
	_, _ = r.db.ExecContext(ctx, `UPDATE pasien SET no_rm = ? WHERE id = ? AND (no_rm IS NULL OR no_rm = '')`, noRM, id)

	return r.FindByID(ctx, int(id))
}

// CreateByBidan inserts a new patient record within a transaction.
func (r *PasienRepository) CreateByBidan(ctx context.Context, tx *sql.Tx, nama string, tglLahir time.Time, jenisKelamin, alamat, noWa string, golDarah *string, userID int) (*models.Pasien, error) {
	result, err := tx.ExecContext(ctx,
		`INSERT INTO pasien (user_id, nama_lengkap, tanggal_lahir, jenis_kelamin, alamat, no_wa, golongan_darah)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, nama, tglLahir, jenisKelamin, alamat, noWa, golDarah,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create pasien by bidan: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get insert id: %w", err)
	}

	noRM := fmt.Sprintf("RM-%05d", id)
	_, _ = tx.ExecContext(ctx, `UPDATE pasien SET no_rm = ? WHERE id = ? AND (no_rm IS NULL OR no_rm = '')`, noRM, id)

	pasien := &models.Pasien{}
	var noRMVal, nikVal, alamatVal, golDarahVal, katVal, alergiVal sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT id, user_id, no_rm, nama_lengkap, nik, tanggal_lahir, jenis_kelamin, kategori_pasien, alamat, no_wa, golongan_darah, riwayat_alergi, created_at, updated_at,
		        TIMESTAMPDIFF(YEAR, tanggal_lahir, CURDATE()) as umur, is_hamil
		 FROM pasien WHERE id = ?`,
		id,
	).Scan(&pasien.ID, &pasien.UserID, &noRMVal, &pasien.NamaLengkap, &nikVal, &pasien.TanggalLahir, &pasien.JenisKelamin,
		&katVal, &alamatVal, &pasien.NoWa, &golDarahVal, &alergiVal, &pasien.CreatedAt, &pasien.UpdatedAt, &pasien.Umur, &pasien.IsHamil)

	if noRMVal.Valid { pasien.NoRM = &noRMVal.String }
	if nikVal.Valid { pasien.NIK = &nikVal.String }
	if katVal.Valid { pasien.KategoriPasien = katVal.String } else { pasien.KategoriPasien = "umum" }
	if alamatVal.Valid { pasien.Alamat = &alamatVal.String }
	if golDarahVal.Valid { pasien.GolonganDarah = &golDarahVal.String }
	if alergiVal.Valid { pasien.RiwayatAlergi = &alergiVal.String }

	return pasien, err
}

// FindByUserID retrieves a patient by their user ID.
func (r *PasienRepository) FindByUserID(ctx context.Context, userID int) (*models.Pasien, error) {
	pasien := &models.Pasien{}
	var noRMVal, nikVal, emailVal, alamatVal, golDarahVal, katVal, alergiVal, kdNama, kdHp, suamiVal sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT p.id, p.user_id, p.no_rm, p.nama_lengkap, p.nik, COALESCE(u.email, ''), p.tanggal_lahir, p.jenis_kelamin, p.kategori_pasien,
		        p.alamat, p.kontak_darurat_nama, p.kontak_darurat_hp, p.nama_suami, p.no_wa, p.golongan_darah, p.riwayat_alergi,
		        p.created_at, p.updated_at, TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()) as umur, p.is_hamil
		 FROM pasien p
		 LEFT JOIN users u ON u.id = p.user_id
		 WHERE p.user_id = ?`,
		userID,
	).Scan(&pasien.ID, &pasien.UserID, &noRMVal, &pasien.NamaLengkap, &nikVal, &emailVal, &pasien.TanggalLahir, &pasien.JenisKelamin,
		&katVal, &alamatVal, &kdNama, &kdHp, &suamiVal, &pasien.NoWa, &golDarahVal, &alergiVal, &pasien.CreatedAt, &pasien.UpdatedAt, &pasien.Umur, &pasien.IsHamil)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find pasien by user ID: %w", err)
	}

	if noRMVal.Valid { pasien.NoRM = &noRMVal.String }
	if nikVal.Valid { pasien.NIK = &nikVal.String }
	if emailVal.Valid { pasien.Email = emailVal.String }
	if katVal.Valid { pasien.KategoriPasien = katVal.String } else { pasien.KategoriPasien = "umum" }
	if alamatVal.Valid { pasien.Alamat = &alamatVal.String }
	if kdNama.Valid { pasien.KontakDaruratNama = &kdNama.String }
	if kdHp.Valid { pasien.KontakDaruratHp = &kdHp.String }
	if suamiVal.Valid { pasien.NamaSuami = &suamiVal.String }
	if golDarahVal.Valid { pasien.GolonganDarah = &golDarahVal.String }
	if alergiVal.Valid { pasien.RiwayatAlergi = &alergiVal.String }

	return pasien, nil
}

// FindByID retrieves a patient by their pasien ID.
func (r *PasienRepository) FindByID(ctx context.Context, id int) (*models.Pasien, error) {
	pasien := &models.Pasien{}
	var noRMVal, nikVal, emailVal, alamatVal, golDarahVal, katVal, alergiVal, kdNama, kdHp, suami sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT p.id, p.user_id, p.no_rm, p.nama_lengkap, p.nik, COALESCE(u.email, ''), p.tanggal_lahir,
		        p.jenis_kelamin, p.kategori_pasien, p.alamat, p.kontak_darurat_nama, p.kontak_darurat_hp,
		        p.nama_suami, p.no_wa, p.golongan_darah, p.riwayat_alergi, p.created_at, p.updated_at,
		        TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()) as umur, p.is_hamil
		 FROM pasien p
		 LEFT JOIN users u ON u.id = p.user_id
		 WHERE p.id = ?`,
		id,
	).Scan(&pasien.ID, &pasien.UserID, &noRMVal, &pasien.NamaLengkap, &nikVal, &emailVal, &pasien.TanggalLahir, &pasien.JenisKelamin,
		&katVal, &alamatVal, &kdNama, &kdHp, &suami, &pasien.NoWa, &golDarahVal, &alergiVal, &pasien.CreatedAt, &pasien.UpdatedAt, &pasien.Umur, &pasien.IsHamil)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find pasien by ID: %w", err)
	}

	if noRMVal.Valid { pasien.NoRM = &noRMVal.String }
	if nikVal.Valid { pasien.NIK = &nikVal.String }
	if emailVal.Valid { pasien.Email = emailVal.String }
	if katVal.Valid { pasien.KategoriPasien = katVal.String } else { pasien.KategoriPasien = "umum" }
	if alamatVal.Valid { pasien.Alamat = &alamatVal.String }
	if kdNama.Valid { pasien.KontakDaruratNama = &kdNama.String }
	if kdHp.Valid { pasien.KontakDaruratHp = &kdHp.String }
	if suami.Valid { pasien.NamaSuami = &suami.String }
	if golDarahVal.Valid { pasien.GolonganDarah = &golDarahVal.String }
	if alergiVal.Valid { pasien.RiwayatAlergi = &alergiVal.String }

	return pasien, nil
}

// Update updates a patient's profile data.
func (r *PasienRepository) Update(ctx context.Context, id int, nama string, tglLahir time.Time, jenisKelamin, alamat, noWa string, golDarah *string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE pasien SET nama_lengkap=?, tanggal_lahir=?, jenis_kelamin=?, alamat=?, no_wa=?, golongan_darah=?
		 WHERE id = ?`,
		nama, tglLahir, jenisKelamin, alamat, noWa, golDarah, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update pasien: %w", err)
	}
	return nil
}

// UpdateDetail updates full patient profile including NIK, KategoriPasien, and RiwayatAlergi.
func (r *PasienRepository) UpdateDetail(ctx context.Context, id int, nama string, tglLahir time.Time, jenisKelamin, alamat, noWa string, golDarah, nik, kategori, alergi *string) error {
	return r.UpdateDetailTx(ctx, nil, id, nama, tglLahir, jenisKelamin, alamat, noWa, golDarah, nik, kategori, alergi)
}

// UpdateDetailTx updates full patient profile optionally within a transaction.
func (r *PasienRepository) UpdateDetailTx(ctx context.Context, tx *sql.Tx, id int, nama string, tglLahir time.Time, jenisKelamin, alamat, noWa string, golDarah, nik, kategori, alergi *string) error {
	query := `UPDATE pasien SET nama_lengkap=?, tanggal_lahir=?, jenis_kelamin=?, alamat=?, no_wa=?, golongan_darah=?, nik=?, kategori_pasien=COALESCE(?, kategori_pasien), riwayat_alergi=COALESCE(?, riwayat_alergi)
		 WHERE id = ?`
	var err error
	if tx != nil {
		_, err = tx.ExecContext(ctx, query, nama, tglLahir, jenisKelamin, alamat, noWa, golDarah, nik, kategori, alergi, id)
	} else {
		_, err = r.db.ExecContext(ctx, query, nama, tglLahir, jenisKelamin, alamat, noWa, golDarah, nik, kategori, alergi, id)
	}
	if err != nil {
		return fmt.Errorf("failed to update pasien detail: %w", err)
	}
	return nil
}

// UpdateExtendedProfile updates patient emergency contact and spouse name.
func (r *PasienRepository) UpdateExtendedProfile(ctx context.Context, id int, kontakDaruratNama, kontakDaruratHp, namaSuami *string) error {
	return r.UpdateExtendedProfileTx(ctx, nil, id, kontakDaruratNama, kontakDaruratHp, namaSuami)
}

// UpdateExtendedProfileTx updates patient emergency contact and spouse name optionally within a transaction.
func (r *PasienRepository) UpdateExtendedProfileTx(ctx context.Context, tx *sql.Tx, id int, kontakDaruratNama, kontakDaruratHp, namaSuami *string) error {
	query := `UPDATE pasien SET kontak_darurat_nama=COALESCE(?, kontak_darurat_nama), kontak_darurat_hp=COALESCE(?, kontak_darurat_hp), nama_suami=COALESCE(?, nama_suami) WHERE id=?`
	if tx != nil {
		_, err := tx.ExecContext(ctx, query, kontakDaruratNama, kontakDaruratHp, namaSuami, id)
		return err
	}
	_, err := r.db.ExecContext(ctx, query, kontakDaruratNama, kontakDaruratHp, namaSuami, id)
	return err
}

// FindAll retrieves all patients with optional search (name, No. RM, NIK, WhatsApp) and pagination.
func (r *PasienRepository) FindAll(ctx context.Context, search string, limit, offset int) ([]models.Pasien, int, error) {
	search = strings.TrimSpace(search)
	var total int
	countQuery := `SELECT COUNT(*) FROM pasien WHERE (? = '' OR nama_lengkap LIKE CONCAT('%', ?, '%') OR no_rm LIKE CONCAT(?, '%') OR no_wa LIKE CONCAT(?, '%') OR nik LIKE CONCAT(?, '%'))`
	err := r.db.QueryRowContext(ctx, countQuery, search, search, search, search, search).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count pasien: %w", err)
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT p.id, p.user_id, p.no_rm, p.nama_lengkap, p.nik, COALESCE(u.email, ''), p.tanggal_lahir,
		        p.jenis_kelamin, p.kategori_pasien, p.alamat, p.kontak_darurat_nama, p.kontak_darurat_hp,
		        p.nama_suami, p.no_wa, p.golongan_darah, p.riwayat_alergi, p.created_at, p.updated_at,
		        TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()) as umur, p.is_hamil
		 FROM pasien p
		 LEFT JOIN users u ON u.id = p.user_id
		 WHERE (? = '' OR p.nama_lengkap LIKE CONCAT('%', ?, '%') OR p.no_rm LIKE CONCAT(?, '%') OR p.no_wa LIKE CONCAT(?, '%') OR p.nik LIKE CONCAT(?, '%'))
		 ORDER BY p.created_at DESC
		 LIMIT ? OFFSET ?`,
		search, search, search, search, search, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query pasien: %w", err)
	}
	defer rows.Close()

	var patients []models.Pasien
	for rows.Next() {
		p := models.Pasien{}
		var noRMVal, nikVal, emailVal, alamatVal, golDarahVal, katVal, alergiVal, kdNama, kdHp, suami sql.NullString
		err := rows.Scan(&p.ID, &p.UserID, &noRMVal, &p.NamaLengkap, &nikVal, &emailVal, &p.TanggalLahir, &p.JenisKelamin,
			&katVal, &alamatVal, &kdNama, &kdHp, &suami, &p.NoWa, &golDarahVal, &alergiVal, &p.CreatedAt, &p.UpdatedAt, &p.Umur, &p.IsHamil)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan pasien row: %w", err)
		}

		if noRMVal.Valid { p.NoRM = &noRMVal.String }
		if nikVal.Valid { p.NIK = &nikVal.String }
		if emailVal.Valid { p.Email = emailVal.String }
		if katVal.Valid { p.KategoriPasien = katVal.String } else { p.KategoriPasien = "umum" }
		if alamatVal.Valid { p.Alamat = &alamatVal.String }
		if kdNama.Valid { p.KontakDaruratNama = &kdNama.String }
		if kdHp.Valid { p.KontakDaruratHp = &kdHp.String }
		if suami.Valid { p.NamaSuami = &suami.String }
		if golDarahVal.Valid { p.GolonganDarah = &golDarahVal.String }
		if alergiVal.Valid { p.RiwayatAlergi = &alergiVal.String }

		patients = append(patients, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("pasien rows iteration error: %w", err)
	}

	return patients, total, nil
}

func (r *PasienRepository) FindByNoWa(ctx context.Context, noWa string) (*models.Pasien, error) {
	pasien := &models.Pasien{}
	var noRMVal, nikVal, alamatVal, golDarahVal, katVal, alergiVal sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, no_rm, nama_lengkap, nik, tanggal_lahir, jenis_kelamin, kategori_pasien, alamat, no_wa, golongan_darah, riwayat_alergi, created_at, updated_at,
		        TIMESTAMPDIFF(YEAR, tanggal_lahir, CURDATE()) as umur, is_hamil
		 FROM pasien WHERE no_wa = ?`,
		noWa,
	).Scan(&pasien.ID, &pasien.UserID, &noRMVal, &pasien.NamaLengkap, &nikVal, &pasien.TanggalLahir, &pasien.JenisKelamin,
		&katVal, &alamatVal, &pasien.NoWa, &golDarahVal, &alergiVal, &pasien.CreatedAt, &pasien.UpdatedAt, &pasien.Umur, &pasien.IsHamil)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find pasien by WhatsApp number: %w", err)
	}

	if noRMVal.Valid { pasien.NoRM = &noRMVal.String }
	if nikVal.Valid { pasien.NIK = &nikVal.String }
	if katVal.Valid { pasien.KategoriPasien = katVal.String } else { pasien.KategoriPasien = "umum" }
	if alamatVal.Valid { pasien.Alamat = &alamatVal.String }
	if golDarahVal.Valid { pasien.GolonganDarah = &golDarahVal.String }
	if alergiVal.Valid { pasien.RiwayatAlergi = &alergiVal.String }

	return pasien, nil
}

// UpdateIsHamil updates the patient's pregnancy status.
func (r *PasienRepository) UpdateIsHamil(ctx context.Context, id int, isHamil bool) error {
	_, err := r.db.ExecContext(ctx, "UPDATE pasien SET is_hamil = ? WHERE id = ?", isHamil, id)
	if err != nil {
		return fmt.Errorf("failed to update is_hamil: %w", err)
	}
	return nil
}

// UpdateIsHamilTx updates the patient's pregnancy status within a transaction.
func (r *PasienRepository) UpdateIsHamilTx(ctx context.Context, tx *sql.Tx, id int, isHamil bool) error {
	_, err := tx.ExecContext(ctx, "UPDATE pasien SET is_hamil = ? WHERE id = ?", isHamil, id)
	if err != nil {
		return fmt.Errorf("failed to update is_hamil in transaction: %w", err)
	}
	return nil
}

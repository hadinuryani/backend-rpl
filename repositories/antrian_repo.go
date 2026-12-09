package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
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
		`SELECT a.id, a.pasien_id, a.tanggal_kunjungan, a.no_antrian, a.no_registrasi, a.layanan_nama, a.layanan_id,
		        a.jam_janji, a.jam_hadir, COALESCE(a.status_kedatangan, 'hadir'), a.keluhan, a.status,
		        a.is_cito, a.prioritas_alasan, a.catatan_pasien, a.alasan_batal, a.dibatalkan_oleh, a.catatan_bidan, a.waktu_selesai,
		        a.is_called, a.waktu_panggil, a.panggilan_ke, a.ruang_panggil, a.created_at, a.updated_at,
		        p.nama_lengkap, COALESCE(p.no_rm,''), COALESCE(p.nik,''), p.no_wa
		 FROM antrian a
		 JOIN pasien p ON p.id = a.pasien_id
		 WHERE a.pasien_id=? ORDER BY a.created_at DESC LIMIT ? OFFSET ?`,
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
		var noReg, layananNama, layananID, jamJanji, jamHadir, ruangPanggil, prioritasAlasan, catPasien, alasanBatal, dibatalkanOleh, catBidan, waktuSel sql.NullString
		rows.Scan(
			&a.ID, &a.PasienID, &tgl, &a.NoAntrian, &noReg, &layananNama, &layananID,
			&jamJanji, &jamHadir, &a.StatusKedatangan, &a.Keluhan, &a.Status,
			&a.IsCito, &prioritasAlasan, &catPasien, &alasanBatal, &dibatalkanOleh, &catBidan, &waktuSel,
			&isCalled, &waktuPanggil, &panggilanKe, &ruangPanggil, &a.CreatedAt, &a.UpdatedAt,
			&a.NamaPasien, &a.NoRM, &a.NIK, &a.NoWa,
		)
		a.TanggalKunjungan = models.DateOnly{Time: tgl}
		if noReg.Valid { a.NoRegistrasi = &noReg.String }
		if layananNama.Valid { a.LayananNama = &layananNama.String }
		if layananID.Valid { a.LayananID = &layananID.String }
		if jamJanji.Valid { a.JamJanji = &jamJanji.String }
		if jamHadir.Valid { a.JamHadir = &jamHadir.String }
		if prioritasAlasan.Valid { a.PrioritasAlasan = &prioritasAlasan.String }
		if catPasien.Valid { a.CatatanPasien = &catPasien.String }
		if alasanBatal.Valid { a.AlasanBatal = &alasanBatal.String }
		if dibatalkanOleh.Valid { a.DibatalkanOleh = &dibatalkanOleh.String }
		if catBidan.Valid { a.CatatanBidan = &catBidan.String }
		if waktuSel.Valid { a.WaktuSelesai = &waktuSel.String }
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
	return r.findByIDQuery(ctx, r.db.QueryRowContext, id)
}

func (r *AntrianRepository) FindByIDTx(ctx context.Context, tx *sql.Tx, id int) (*models.Antrian, error) {
	if tx == nil {
		return r.FindByID(ctx, id)
	}
	return r.findByIDQuery(ctx, tx.QueryRowContext, id)
}

func (r *AntrianRepository) findByIDQuery(ctx context.Context, queryRow func(context.Context, string, ...interface{}) *sql.Row, id int) (*models.Antrian, error) {
	a := &models.Antrian{}
	var tgl time.Time
	var noReg, layananNama, layananID, jamJanji, jamHadir, catPasien, alasanBatal, dibatalkanOleh, catBidan, waktuSel sql.NullString
	var golDarah, alamat, noWa, email, namaSuami, jenisKelamin, noRM, nik, katPasien, ruangPanggil, prioritasAlasan, riwayatAlergi sql.NullString
	var isHamil, isCalled sql.NullBool
	var waktuPanggil sql.NullTime
	var panggilanKe sql.NullInt32
	err := queryRow(ctx,
		`SELECT a.id, a.pasien_id, a.tanggal_kunjungan, a.no_antrian, a.no_registrasi, a.layanan_nama, a.layanan_id,
		        a.jam_janji, a.jam_hadir, COALESCE(a.status_kedatangan, 'hadir'), a.keluhan, a.status,
		        a.is_cito, a.prioritas_alasan, a.catatan_pasien, a.alasan_batal, a.dibatalkan_oleh, a.catatan_bidan, a.waktu_selesai,
		        a.is_called, a.waktu_panggil, a.panggilan_ke, a.ruang_panggil, a.created_at, a.updated_at,
		        p.nama_lengkap, p.no_rm, p.nik, p.kategori_pasien, p.golongan_darah, p.riwayat_alergi, p.alamat, p.no_wa, COALESCE(u.email,''), p.nama_suami, p.jenis_kelamin,
		        TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()) as umur, p.is_hamil
		 FROM antrian a
		 JOIN pasien p ON p.id=a.pasien_id
		 LEFT JOIN users u ON u.id=p.user_id
		 WHERE a.id=?`, id,
	).Scan(&a.ID, &a.PasienID, &tgl, &a.NoAntrian, &noReg, &layananNama, &layananID,
		&jamJanji, &jamHadir, &a.StatusKedatangan, &a.Keluhan, &a.Status,
		&a.IsCito, &prioritasAlasan, &catPasien, &alasanBatal, &dibatalkanOleh, &catBidan, &waktuSel,
		&isCalled, &waktuPanggil, &panggilanKe, &ruangPanggil, &a.CreatedAt, &a.UpdatedAt,
		&a.NamaPasien, &noRM, &nik, &katPasien, &golDarah, &riwayatAlergi, &alamat, &noWa, &email, &namaSuami, &jenisKelamin, &a.Umur, &isHamil)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	a.TanggalKunjungan = models.DateOnly{Time: tgl}
	if noReg.Valid { a.NoRegistrasi = &noReg.String }
	if layananNama.Valid { a.LayananNama = &layananNama.String }
	if layananID.Valid { a.LayananID = &layananID.String }
	if jamJanji.Valid { a.JamJanji = &jamJanji.String }
	if jamHadir.Valid { a.JamHadir = &jamHadir.String }
	if catPasien.Valid { a.CatatanPasien = &catPasien.String }
	if alasanBatal.Valid { a.AlasanBatal = &alasanBatal.String }
	if dibatalkanOleh.Valid { a.DibatalkanOleh = &dibatalkanOleh.String }
	if catBidan.Valid { a.CatatanBidan = &catBidan.String }
	if waktuSel.Valid { a.WaktuSelesai = &waktuSel.String }
	if prioritasAlasan.Valid { a.PrioritasAlasan = &prioritasAlasan.String }
	if isCalled.Valid { a.IsCalled = isCalled.Bool }
	if waktuPanggil.Valid { a.WaktuPanggil = &waktuPanggil.Time }
	if panggilanKe.Valid { a.PanggilanKe = int(panggilanKe.Int32) }
	if ruangPanggil.Valid { a.RuangPanggil = ruangPanggil.String } else { a.RuangPanggil = "Ruang Periksa Bidan" }
	if noRM.Valid { a.NoRM = noRM.String }
	if nik.Valid { a.NIK = nik.String }
	if katPasien.Valid { a.KategoriPasien = katPasien.String } else { a.KategoriPasien = "umum" }
	if golDarah.Valid { a.GolonganDarah = golDarah.String }
	if riwayatAlergi.Valid { a.RiwayatAlergi = riwayatAlergi.String } else { a.RiwayatAlergi = "Tidak Ada Alergi" }
	if alamat.Valid { a.Alamat = alamat.String }
	if noWa.Valid { a.NoWa = noWa.String }
	if email.Valid { a.Email = email.String }
	if namaSuami.Valid { a.NamaSuami = namaSuami.String }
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
	baseCols := `SELECT a.id, a.pasien_id, a.tanggal_kunjungan, a.no_antrian, a.no_registrasi, a.layanan_nama, a.layanan_id,
		         a.jam_janji, a.jam_hadir, COALESCE(a.status_kedatangan, 'hadir'), a.keluhan, a.status,
		         a.is_cito, a.prioritas_alasan, a.catatan_pasien, a.waktu_selesai,
		         a.is_called, a.waktu_panggil, a.panggilan_ke, a.ruang_panggil, a.created_at, a.updated_at,
		         p.nama_lengkap, p.no_rm, p.nik, COALESCE(p.golongan_darah, ''), TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()) as umur, p.riwayat_alergi,
		         p.no_wa, COALESCE(u.email, ''), COALESCE(p.nama_suami, '')
		         FROM antrian a
		         JOIN pasien p ON p.id=a.pasien_id
		         LEFT JOIN users u ON u.id=p.user_id`

	if status != "" {
		query = baseCols + ` WHERE a.tanggal_kunjungan=? AND a.status=? ORDER BY a.is_cito DESC, a.no_antrian ASC LIMIT ? OFFSET ?`
		args = []interface{}{dateStr, status, limit, offset}
	} else {
		query = baseCols + ` WHERE a.tanggal_kunjungan=? ORDER BY a.is_cito DESC, a.no_antrian ASC LIMIT ? OFFSET ?`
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
		var noReg, layananNama, layananID, jamJanji, jamHadir, catPasien, waktuSel, ruangPanggil, noRM, nik, golDarah, prioritasAlasan, riwayatAlergi sql.NullString
		rows.Scan(&a.ID, &a.PasienID, &tgl, &a.NoAntrian, &noReg, &layananNama, &layananID,
			&jamJanji, &jamHadir, &a.StatusKedatangan, &a.Keluhan, &a.Status,
			&a.IsCito, &prioritasAlasan, &catPasien, &waktuSel,
			&isCalled, &waktuPanggil, &panggilanKe, &ruangPanggil, &a.CreatedAt, &a.UpdatedAt,
			&a.NamaPasien, &noRM, &nik, &golDarah, &a.Umur, &riwayatAlergi, &a.NoWa, &a.Email, &a.NamaSuami)
		a.TanggalKunjungan = models.DateOnly{Time: tgl}
		if noReg.Valid { a.NoRegistrasi = &noReg.String }
		if layananNama.Valid { a.LayananNama = &layananNama.String }
		if layananID.Valid { a.LayananID = &layananID.String }
		if jamJanji.Valid { a.JamJanji = &jamJanji.String }
		if jamHadir.Valid { a.JamHadir = &jamHadir.String }
		if catPasien.Valid { a.CatatanPasien = &catPasien.String }
		if waktuSel.Valid { a.WaktuSelesai = &waktuSel.String }
		if prioritasAlasan.Valid { a.PrioritasAlasan = &prioritasAlasan.String }
		if isCalled.Valid { a.IsCalled = isCalled.Bool }
		if waktuPanggil.Valid { a.WaktuPanggil = &waktuPanggil.Time }
		if panggilanKe.Valid { a.PanggilanKe = int(panggilanKe.Int32) }
		if ruangPanggil.Valid { a.RuangPanggil = ruangPanggil.String } else { a.RuangPanggil = "Ruang Periksa Bidan" }
		if noRM.Valid { a.NoRM = noRM.String }
		if nik.Valid { a.NIK = nik.String }
		if golDarah.Valid { a.GolonganDarah = golDarah.String }
		if riwayatAlergi.Valid { a.RiwayatAlergi = riwayatAlergi.String } else { a.RiwayatAlergi = "Tidak Ada Alergi" }
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *AntrianRepository) UpdateVisitMeta(ctx context.Context, id int, noRegistrasi, layananNama, layananID, jamJanji, jamHadir, statusKedatangan, catatanPasien string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE antrian SET
			no_registrasi = COALESCE(NULLIF(?, ''), no_registrasi),
			layanan_nama = COALESCE(NULLIF(?, ''), layanan_nama),
			layanan_id = COALESCE(NULLIF(?, ''), layanan_id),
			jam_janji = COALESCE(NULLIF(?, ''), jam_janji),
			jam_hadir = COALESCE(NULLIF(?, ''), jam_hadir),
			status_kedatangan = COALESCE(NULLIF(?, ''), status_kedatangan),
			catatan_pasien = COALESCE(NULLIF(?, ''), catatan_pasien)
		WHERE id = ?
	`, noRegistrasi, layananNama, layananID, jamJanji, jamHadir, statusKedatangan, catatanPasien, id)
	return err
}

func (r *AntrianRepository) CountActiveByDate(ctx context.Context, dateStr string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM antrian WHERE tanggal_kunjungan = ? AND status != 'batal'`, dateStr).Scan(&count)
	return count, err
}

func (r *AntrianRepository) UpdateStatus(ctx context.Context, id int, status string) error {
	if status == "selesai" {
		loc, _ := time.LoadLocation("Asia/Jakarta")
		waktuSelesai := time.Now().In(loc).Format("15:04") + " WIB"
		_, err := r.db.ExecContext(ctx, `UPDATE antrian SET status=?, waktu_selesai=? WHERE id=?`, status, waktuSelesai, id)
		return err
	}
	_, err := r.db.ExecContext(ctx, `UPDATE antrian SET status=? WHERE id=?`, status, id)
	return err
}

func (r *AntrianRepository) UpdateStatusWithNote(ctx context.Context, id int, status, catatanBidan string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE antrian SET status=?, catatan_bidan=COALESCE(NULLIF(?, ''), catatan_bidan) WHERE id=?`, status, catatanBidan, id)
	return err
}

func (r *AntrianRepository) CancelWithReason(ctx context.Context, id int, reason, cancelledBy string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE antrian SET status='batal', alasan_batal=?, dibatalkan_oleh=? WHERE id=?`,
		reason, cancelledBy, id,
	)
	return err
}

func (r *AntrianRepository) FindAllBidan(ctx context.Context, statusFilter string, search string, limit, offset int) ([]models.Antrian, int, error) {
	statusFilter = strings.TrimSpace(statusFilter)
	search = strings.TrimSpace(search)
	var total int
	r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM antrian a JOIN pasien p ON p.id=a.pasien_id
		WHERE (? = '' OR ? = 'semua' OR a.status = ?)
		  AND (? = '' OR p.nama_lengkap LIKE CONCAT('%', ?, '%') OR a.no_antrian LIKE CONCAT(?, '%') OR p.no_rm LIKE CONCAT(?, '%'))
	`, statusFilter, statusFilter, statusFilter, search, search, search, search).Scan(&total)

	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id, a.pasien_id, a.tanggal_kunjungan, a.no_antrian, a.no_registrasi, a.layanan_nama, a.layanan_id,
		       a.jam_janji, a.jam_hadir, COALESCE(a.status_kedatangan, 'belum'), a.keluhan, a.status,
		       a.is_cito, a.prioritas_alasan, a.catatan_pasien, a.alasan_batal, a.dibatalkan_oleh, a.catatan_bidan, a.waktu_selesai,
		       a.is_called, a.waktu_panggil, a.panggilan_ke, a.ruang_panggil, a.created_at, a.updated_at,
		       p.nama_lengkap, p.no_rm, p.nik, p.no_wa, COALESCE(u.email, ''), COALESCE(p.golongan_darah, ''), TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()) as umur, p.riwayat_alergi
		FROM antrian a
		JOIN pasien p ON p.id = a.pasien_id
		LEFT JOIN users u ON u.id = p.user_id
		WHERE (? = '' OR ? = 'semua' OR a.status = ?)
		  AND (? = '' OR p.nama_lengkap LIKE CONCAT('%', ?, '%') OR a.no_antrian LIKE CONCAT(?, '%') OR p.no_rm LIKE CONCAT(?, '%'))
		ORDER BY a.tanggal_kunjungan DESC, a.created_at DESC
		LIMIT ? OFFSET ?
	`, statusFilter, statusFilter, statusFilter, search, search, search, search, limit, offset)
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
		var noReg, layananNama, layananID, jamJanji, jamHadir, prioritas, catPasien, alasanBatal, dibatalkanOleh, catBidan, waktuSel, ruangPanggil, noRM, nik, golDarah, alergi sql.NullString
		if err := rows.Scan(
			&a.ID, &a.PasienID, &tgl, &a.NoAntrian, &noReg, &layananNama, &layananID,
			&jamJanji, &jamHadir, &a.StatusKedatangan, &a.Keluhan, &a.Status,
			&a.IsCito, &prioritas, &catPasien, &alasanBatal, &dibatalkanOleh, &catBidan, &waktuSel,
			&isCalled, &waktuPanggil, &panggilanKe, &ruangPanggil, &a.CreatedAt, &a.UpdatedAt,
			&a.NamaPasien, &noRM, &nik, &a.NoWa, &a.Email, &golDarah, &a.Umur, &alergi,
		); err != nil {
			return nil, 0, err
		}
		a.TanggalKunjungan = models.DateOnly{Time: tgl}
		if noReg.Valid { a.NoRegistrasi = &noReg.String }
		if layananNama.Valid { a.LayananNama = &layananNama.String }
		if layananID.Valid { a.LayananID = &layananID.String }
		if jamJanji.Valid { a.JamJanji = &jamJanji.String }
		if jamHadir.Valid { a.JamHadir = &jamHadir.String }
		if prioritas.Valid { a.PrioritasAlasan = &prioritas.String }
		if catPasien.Valid { a.CatatanPasien = &catPasien.String }
		if alasanBatal.Valid { a.AlasanBatal = &alasanBatal.String }
		if dibatalkanOleh.Valid { a.DibatalkanOleh = &dibatalkanOleh.String }
		if catBidan.Valid { a.CatatanBidan = &catBidan.String }
		if waktuSel.Valid { a.WaktuSelesai = &waktuSel.String }
		if isCalled.Valid { a.IsCalled = isCalled.Bool }
		if waktuPanggil.Valid { a.WaktuPanggil = &waktuPanggil.Time }
		if panggilanKe.Valid { a.PanggilanKe = int(panggilanKe.Int32) }
		if ruangPanggil.Valid { a.RuangPanggil = ruangPanggil.String }
		if noRM.Valid { a.NoRM = noRM.String }
		if nik.Valid { a.NIK = nik.String }
		if golDarah.Valid { a.GolonganDarah = golDarah.String }
		if alergi.Valid { a.RiwayatAlergi = alergi.String } else { a.RiwayatAlergi = "Tidak Ada Alergi" }
		list = append(list, a)
	}
	return list, total, rows.Err()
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

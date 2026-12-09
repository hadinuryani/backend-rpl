package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/models"
)

type CreateRekamMedisParams struct {
	AntrianID         int
	BidanID           int
	KategoriKunjungan string
	KeluhanUtama      string
	HPHT              *string
	HPL               *string
	UsiaKehamilan     *string
	GPA               *string
	TekananDarah      *string
	BeratBadan        *float64
	TinggiBadan       *float64
	LingkarKepala     *float64
	SuhuTubuh         *float64
	TinggiFundusUteri *float64
	KondisiJanin      *string
	DJJ               *int
	LILA              *float64
	PosisiJanin       *string
	MetodeKB          *string
	TanggalKembaliKB  *string
	NamaAnak          *string
	TanggalLahirAnak  *string
	JenisVaksin       *string
	Tindakan          *string
	CatatanTambahan   *string
	Saran             *string
	RencanaKontrol    *string
	Details           []struct {
		ObatID, Jumlah     int
		Dosis, AturanPakai string
		Catatan            *string
	}
}

type RekamMedisRepository struct {
	db *sql.DB
}

func NewRekamMedisRepository(db *sql.DB) *RekamMedisRepository {
	return &RekamMedisRepository{db: db}
}

// CreateWithResepTx creates rekam medis + resep + detail_resep in a transaction.
// Also deducts medicine stock from inventori for each prescribed item.
func (r *RekamMedisRepository) CreateWithResepTx(ctx context.Context, tx *sql.Tx, bidanID, antrianID int, keluhanUtama string, tekananDarah *string, beratBadan, tinggiFundus *float64, kondisiJanin, catatan *string, details []struct{ ObatID, Jumlah int; Dosis, AturanPakai string; Catatan *string }) (int, int, error) {
	params := CreateRekamMedisParams{
		AntrianID:         antrianID,
		BidanID:           bidanID,
		KategoriKunjungan: "umum",
		KeluhanUtama:      keluhanUtama,
		TekananDarah:      tekananDarah,
		BeratBadan:        beratBadan,
		TinggiFundusUteri: tinggiFundus,
		KondisiJanin:      kondisiJanin,
		CatatanTambahan:   catatan,
		Details:           details,
	}
	return r.CreateWithParamsTx(ctx, tx, params)
}

// CreateWithParamsTx creates full clinical record with ANC, KB, and Imunisasi details
func (r *RekamMedisRepository) CreateWithParamsTx(ctx context.Context, tx *sql.Tx, p CreateRekamMedisParams) (int, int, error) {
	kat := p.KategoriKunjungan
	if kat == "" {
		kat = "umum"
	}

	result, err := tx.ExecContext(ctx,
		`INSERT INTO rekam_medis (
			antrian_id, kategori_kunjungan, bidan_id, keluhan_utama, tindakan,
			hpht, hpl, usia_kehamilan, gpa,
			tekanan_darah, berat_badan, tinggi_badan, lingkar_kepala, suhu_tubuh,
			tinggi_fundus_uteri, kondisi_janin, djj, lila, posisi_janin,
			metode_kb, tanggal_kembali_kb,
			nama_anak, tanggal_lahir_anak, jenis_vaksin,
			catatan_tambahan, saran, rencana_kontrol
		 ) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.AntrianID, kat, p.BidanID, p.KeluhanUtama, p.Tindakan,
		p.HPHT, p.HPL, p.UsiaKehamilan, p.GPA,
		p.TekananDarah, p.BeratBadan, p.TinggiBadan, p.LingkarKepala, p.SuhuTubuh,
		p.TinggiFundusUteri, p.KondisiJanin, p.DJJ, p.LILA, p.PosisiJanin,
		p.MetodeKB, p.TanggalKembaliKB,
		p.NamaAnak, p.TanggalLahirAnak, p.JenisVaksin,
		p.CatatanTambahan, p.Saran, p.RencanaKontrol,
	)
	if err != nil {
		return 0, 0, fmt.Errorf("insert rekam_medis: %w", err)
	}
	rmID, err := result.LastInsertId()
	if err != nil {
		return 0, 0, err
	}

	// 2. Insert resep
	result, err = tx.ExecContext(ctx,
		`INSERT INTO resep (rekam_medis_id) VALUES (?)`, rmID,
	)
	if err != nil {
		return 0, 0, fmt.Errorf("insert resep: %w", err)
	}
	resepID, err := result.LastInsertId()
	if err != nil {
		return 0, 0, err
	}

	// 3. Insert detail_resep + deduct stock
	for _, d := range p.Details {
		jumlah := d.Jumlah
		if jumlah < 1 {
			jumlah = 1
		}

		_, err = tx.ExecContext(ctx,
			`INSERT INTO detail_resep (resep_id, obat_id, jumlah, dosis, aturan_pakai, catatan)
			 VALUES (?,?,?,?,?,?)`,
			resepID, d.ObatID, jumlah, d.Dosis, d.AturanPakai, d.Catatan,
		)
		if err != nil {
			return 0, 0, fmt.Errorf("insert detail_resep: %w", err)
		}

		// 4. Deduct stock from inventori (by obat_id)
		var inventoriID, currentStok int
		err = tx.QueryRowContext(ctx,
			`SELECT id, jumlah_stok FROM inventori WHERE obat_id = ? FOR UPDATE`, d.ObatID,
		).Scan(&inventoriID, &currentStok)
		if err != nil {
			if err == sql.ErrNoRows {
				return 0, 0, fmt.Errorf("stok inventori untuk obat ID %d tidak ditemukan", d.ObatID)
			}
			return 0, 0, fmt.Errorf("cek stok inventori: %w", err)
		}
		if currentStok < jumlah {
			return 0, 0, fmt.Errorf("stok obat tidak mencukupi (tersedia: %d, dibutuhkan: %d)", currentStok, jumlah)
		}

		_, err = tx.ExecContext(ctx,
			`UPDATE inventori SET jumlah_stok = jumlah_stok - ? WHERE id = ?`,
			jumlah, inventoriID)
		if err != nil {
			return 0, 0, fmt.Errorf("deduct stock: %w", err)
		}

		// 5. Log stock history
		keterangan := fmt.Sprintf("Resep pasien (antrian #%d)", p.AntrianID)
		_, err = tx.ExecContext(ctx,
			`INSERT INTO riwayat_stok (inventori_id, bidan_id, jenis_transaksi, jumlah, keterangan)
			 VALUES (?,?,'keluar',?,?)`,
			inventoriID, p.BidanID, jumlah, keterangan)
		if err != nil {
			return 0, 0, fmt.Errorf("insert riwayat_stok: %w", err)
		}

		// 6. Recalculate stock status
		r.recalcStatusInTx(ctx, tx, inventoriID)
	}

	return int(rmID), int(resepID), nil
}

func (r *RekamMedisRepository) scanRekamMedis(scanner interface {
	Scan(dest ...interface{}) error
}) (*models.RekamMedis, error) {
	rm := &models.RekamMedis{}
	var tglKunjungan, hphtBytes, hplBytes, tglKembaliKBBytes, tglLahirAnakBytes []byte
	var noRM, nik, golDarah, layananNama sql.NullString

	err := scanner.Scan(
		&rm.ID, &rm.AntrianID, &rm.KategoriKunjungan, &rm.BidanID, &rm.PasienID,
		&rm.KeluhanUtama, &rm.Tindakan, &hphtBytes, &hplBytes, &rm.UsiaKehamilan, &rm.GPA,
		&rm.TekananDarah, &rm.BeratBadan, &rm.TinggiBadan, &rm.LingkarKepala, &rm.SuhuTubuh,
		&rm.TinggiFundusUteri, &rm.KondisiJanin, &rm.DJJ, &rm.LILA, &rm.PosisiJanin,
		&rm.MetodeKB, &tglKembaliKBBytes,
		&rm.NamaAnak, &tglLahirAnakBytes, &rm.JenisVaksin,
		&rm.CatatanTambahan, &rm.Saran, &rm.RencanaKontrol, &rm.CreatedAt,
		&rm.NamaPasien, &noRM, &nik, &rm.Umur, &golDarah, &layananNama, &tglKunjungan, &rm.NamaBidan,
	)
	if err != nil {
		return nil, err
	}

	if noRM.Valid { rm.NoRM = noRM.String }
	if nik.Valid { rm.NIK = nik.String }
	if golDarah.Valid { rm.GolonganDarah = golDarah.String }
	if layananNama.Valid { rm.LayananNama = layananNama.String }

	if len(hphtBytes) > 0 {
		str := string(hphtBytes)
		rm.HPHT = &str
	}
	if len(hplBytes) > 0 {
		str := string(hplBytes)
		rm.HPL = &str
	}
	if len(tglKembaliKBBytes) > 0 {
		str := string(tglKembaliKBBytes)
		rm.TanggalKembaliKB = &str
	}
	if len(tglLahirAnakBytes) > 0 {
		str := string(tglLahirAnakBytes)
		rm.TanggalLahirAnak = &str
	}
	if len(tglKunjungan) > 0 {
		parsed, err := time.Parse("2006-01-02", string(tglKunjungan))
		if err == nil {
			rm.TanggalKunjungan = parsed.Format("2006-01-02")
		} else {
			rm.TanggalKunjungan = string(tglKunjungan)
		}
	}

	return rm, nil
}

const selectRekamMedisCols = `
	rm.id, rm.antrian_id, COALESCE(rm.kategori_kunjungan, 'umum'), rm.bidan_id, p.id,
	rm.keluhan_utama, rm.tindakan, rm.hpht, rm.hpl, rm.usia_kehamilan, rm.gpa,
	rm.tekanan_darah, rm.berat_badan, rm.tinggi_badan, rm.lingkar_kepala, rm.suhu_tubuh,
	rm.tinggi_fundus_uteri, rm.kondisi_janin, rm.djj, rm.lila, rm.posisi_janin,
	rm.metode_kb, rm.tanggal_kembali_kb,
	rm.nama_anak, rm.tanggal_lahir_anak, rm.jenis_vaksin,
	rm.catatan_tambahan, rm.saran, rm.rencana_kontrol, rm.created_at,
	p.nama_lengkap, p.no_rm, p.nik, TIMESTAMPDIFF(YEAR, p.tanggal_lahir, CURDATE()), p.golongan_darah, COALESCE(a.layanan_nama, ''), a.tanggal_kunjungan, b.nama_lengkap
`

func (r *RekamMedisRepository) FindAll(ctx context.Context, search, kategori string, limit, offset int) ([]models.RekamMedis, int, error) {
	search = strings.TrimSpace(search)
	kategori = strings.TrimSpace(kategori)
	var total int
	countQ := `
		SELECT COUNT(*) FROM rekam_medis rm
		JOIN antrian a ON a.id = rm.antrian_id
		JOIN pasien p ON p.id = a.pasien_id
		WHERE (? = '' OR ? = 'semua' OR rm.kategori_kunjungan = ? OR a.layanan_nama LIKE CONCAT('%', ?, '%'))
		  AND (? = '' OR p.nama_lengkap LIKE CONCAT('%', ?, '%') OR p.no_rm LIKE CONCAT(?, '%') OR p.nik LIKE CONCAT(?, '%') OR rm.keluhan_utama LIKE CONCAT('%', ?, '%') OR a.layanan_nama LIKE CONCAT('%', ?, '%'))
	`
	if err := r.db.QueryRowContext(ctx, countQ, kategori, kategori, kategori, kategori, search, search, search, search, search, search).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT `+selectRekamMedisCols+`
		 FROM rekam_medis rm
		 JOIN antrian a ON a.id = rm.antrian_id
		 JOIN pasien p ON p.id = a.pasien_id
		 JOIN bidan b ON b.id = rm.bidan_id
		 WHERE (? = '' OR ? = 'semua' OR rm.kategori_kunjungan = ? OR a.layanan_nama LIKE CONCAT('%', ?, '%'))
		   AND (? = '' OR p.nama_lengkap LIKE CONCAT('%', ?, '%') OR p.no_rm LIKE CONCAT(?, '%') OR p.nik LIKE CONCAT(?, '%') OR rm.keluhan_utama LIKE CONCAT('%', ?, '%') OR a.layanan_nama LIKE CONCAT('%', ?, '%'))
		 ORDER BY rm.created_at DESC LIMIT ? OFFSET ?`,
		kategori, kategori, kategori, kategori, search, search, search, search, search, search, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.RekamMedis
	for rows.Next() {
		rm, err := r.scanRekamMedis(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, *rm)
	}
	return list, total, rows.Err()
}

func (r *RekamMedisRepository) FindByID(ctx context.Context, id int) (*models.RekamMedis, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+selectRekamMedisCols+`
		 FROM rekam_medis rm
		 JOIN antrian a ON a.id = rm.antrian_id
		 JOIN pasien p ON p.id = a.pasien_id
		 JOIN bidan b ON b.id = rm.bidan_id
		 WHERE rm.id = ?`, id,
	)

	rm, err := r.scanRekamMedis(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("find rekam_medis: %w", err)
	}
	return rm, nil
}

func (r *RekamMedisRepository) FindByPasienID(ctx context.Context, pasienID, limit, offset int) ([]models.RekamMedis, int, error) {
	var total int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM rekam_medis rm JOIN antrian a ON a.id = rm.antrian_id WHERE a.pasien_id = ?`, pasienID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT `+selectRekamMedisCols+`
		 FROM rekam_medis rm
		 JOIN antrian a ON a.id = rm.antrian_id
		 JOIN pasien p ON p.id = a.pasien_id
		 JOIN bidan b ON b.id = rm.bidan_id
		 WHERE a.pasien_id = ?
		 ORDER BY rm.created_at DESC LIMIT ? OFFSET ?`, pasienID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []models.RekamMedis
	for rows.Next() {
		rm, err := r.scanRekamMedis(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, *rm)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *RekamMedisRepository) Update(ctx context.Context, id int, keluhanUtama string, tekananDarah *string, beratBadan, tinggiFundus *float64, kondisiJanin, catatan *string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE rekam_medis SET keluhan_utama=?, tekanan_darah=?, berat_badan=?, tinggi_fundus_uteri=?, kondisi_janin=?, catatan_tambahan=? WHERE id=?`,
		keluhanUtama, tekananDarah, beratBadan, tinggiFundus, kondisiJanin, catatan, id,
	)
	return err
}

func (r *RekamMedisRepository) FindResepByRekamMedisID(ctx context.Context, rmID int) (*models.Resep, error) {
	resep := &models.Resep{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, rekam_medis_id, created_at FROM resep WHERE rekam_medis_id = ?`, rmID,
	).Scan(&resep.ID, &resep.RekamMedisID, &resep.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT dr.id, dr.resep_id, dr.obat_id, dr.jumlah, dr.dosis, dr.aturan_pakai, dr.catatan, o.nama_obat
		 FROM detail_resep dr JOIN obat o ON o.id = dr.obat_id
		 WHERE dr.resep_id = ?`, resep.ID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		d := models.DetailResep{}
		err := rows.Scan(&d.ID, &d.ResepID, &d.ObatID, &d.Jumlah, &d.Dosis, &d.AturanPakai, &d.Catatan, &d.NamaObat)
		if err != nil {
			return nil, err
		}
		resep.Details = append(resep.Details, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return resep, nil
}

func (r *RekamMedisRepository) recalcStatusInTx(ctx context.Context, tx *sql.Tx, inventoriID int) error {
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

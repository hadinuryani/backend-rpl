package repositories

import (
	"context"
	"database/sql"
	"strings"

	"ic-plus-backend/models"
)

type LaporanRepository struct {
	db *sql.DB
}

func NewLaporanRepository(db *sql.DB) *LaporanRepository {
	return &LaporanRepository{db: db}
}

func (r *LaporanRepository) GetLaporanKunjungan(ctx context.Context, startDate, endDate string) (*models.LaporanKunjungan, error) {
	lap := &models.LaporanKunjungan{
		BreakdownMetodeKB: make(map[string]int),
		TopVaksin:         []models.StatItem{},
		TopLayanan:        []models.StatItem{},
		TopObatKeluar:     []models.StatItem{},
	}

	whereClause := "1=1"
	args := []interface{}{}
	if startDate != "" && endDate != "" {
		whereClause = "rm.created_at >= ? AND rm.created_at < DATE_ADD(?, INTERVAL 1 DAY)"
		args = append(args, startDate, endDate)
	}

	// 1. Total visits and breakdown by category
	rows, err := r.db.QueryContext(ctx,
		`SELECT COALESCE(kategori_kunjungan, 'umum') AS kat, COUNT(*) 
		 FROM rekam_medis rm 
		 WHERE `+whereClause+` 
		 GROUP BY kat`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	total := 0
	for rows.Next() {
		var kat string
		var count int
		if err := rows.Scan(&kat, &count); err == nil {
			total += count
			switch strings.ToLower(kat) {
			case "anc":
				lap.TotalANC = count
			case "kb":
				lap.TotalKB = count
			case "imunisasi":
				lap.TotalImunisasi = count
			case "nifas":
				lap.TotalNifas = count
			default:
				lap.TotalUmum += count
			}
		}
	}
	_ = rows.Err()
	lap.TotalKunjungan = total

	// 2. Breakdown KB methods
	kbWhere := whereClause + " AND rm.metode_kb IS NOT NULL AND rm.metode_kb != ''"
	kbRows, err := r.db.QueryContext(ctx,
		`SELECT rm.metode_kb, COUNT(*) 
		 FROM rekam_medis rm 
		 WHERE `+kbWhere+` 
		 GROUP BY rm.metode_kb`, args...)
	if err == nil {
		defer kbRows.Close()
		for kbRows.Next() {
			var metode string
			var count int
			if err := kbRows.Scan(&metode, &count); err == nil {
				lap.BreakdownMetodeKB[metode] = count
			}
		}
		_ = kbRows.Err()
	}

	// 3. Top Vaksin
	vaksinWhere := whereClause + " AND rm.jenis_vaksin IS NOT NULL AND rm.jenis_vaksin != ''"
	vaksinRows, err := r.db.QueryContext(ctx,
		`SELECT rm.jenis_vaksin, COUNT(*) as cnt 
		 FROM rekam_medis rm 
		 WHERE `+vaksinWhere+` 
		 GROUP BY rm.jenis_vaksin 
		 ORDER BY cnt DESC LIMIT 5`, args...)
	if err == nil {
		defer vaksinRows.Close()
		for vaksinRows.Next() {
			var item models.StatItem
			if err := vaksinRows.Scan(&item.Nama, &item.Jumlah); err == nil {
				lap.TopVaksin = append(lap.TopVaksin, item)
			}
		}
		_ = vaksinRows.Err()
	}

	// 4. Top Layanan Medis (from tagihan_item)
	layananWhere := "ti.jenis_item = 'layanan'"
	layananArgs := []interface{}{}
	if startDate != "" && endDate != "" {
		layananWhere += " AND t.created_at >= ? AND t.created_at < DATE_ADD(?, INTERVAL 1 DAY)"
		layananArgs = append(layananArgs, startDate, endDate)
	}
	layananRows, err := r.db.QueryContext(ctx,
		`SELECT ti.nama_item, SUM(ti.jumlah) as cnt
		 FROM tagihan_item ti
		 JOIN tagihan t ON t.id = ti.tagihan_id
		 WHERE `+layananWhere+`
		 GROUP BY ti.nama_item
		 ORDER BY cnt DESC LIMIT 5`, layananArgs...)
	if err == nil {
		defer layananRows.Close()
		for layananRows.Next() {
			var item models.StatItem
			if err := layananRows.Scan(&item.Nama, &item.Jumlah); err == nil {
				lap.TopLayanan = append(lap.TopLayanan, item)
			}
		}
		_ = layananRows.Err()
	}

	// 5. Top Obat Keluar
	obatWhere := "1=1"
	obatArgs := []interface{}{}
	if startDate != "" && endDate != "" {
		obatWhere += " AND rm.created_at >= ? AND rm.created_at < DATE_ADD(?, INTERVAL 1 DAY)"
		obatArgs = append(obatArgs, startDate, endDate)
	}
	obatRows, err := r.db.QueryContext(ctx,
		`SELECT o.nama_obat, SUM(dr.jumlah) as cnt
		 FROM detail_resep dr
		 JOIN resep r ON r.id = dr.resep_id
		 JOIN rekam_medis rm ON rm.id = r.rekam_medis_id
		 JOIN obat o ON o.id = dr.obat_id
		 WHERE `+obatWhere+`
		 GROUP BY o.nama_obat
		 ORDER BY cnt DESC LIMIT 5`, obatArgs...)
	if err == nil {
		defer obatRows.Close()
		for obatRows.Next() {
			var item models.StatItem
			if err := obatRows.Scan(&item.Nama, &item.Jumlah); err == nil {
				lap.TopObatKeluar = append(lap.TopObatKeluar, item)
			}
		}
		_ = obatRows.Err()
	}

	return lap, nil
}

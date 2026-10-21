package seeder

import (
	"database/sql"
	"fmt"
	"log"
)

// SeedTarif seeds clinic service tariffs idempotently.
func SeedTarif(db *sql.DB) error {
	type TarifItem struct {
		Nama      string
		Kategori  string
		Biaya     float64
		Deskripsi string
	}

	tarifs := []TarifItem{
		{
			Nama:      "Pemeriksaan Kehamilan (ANC Terpadu)",
			Kategori:  "anc",
			Biaya:     50000,
			Deskripsi: "Pemeriksaan tensi, berat badan, TFU, denyut jantung janin (DJJ), dan edukasi kehamilan buku KIA",
		},
		{
			Nama:      "Pemeriksaan USG Kebidanan 2D",
			Kategori:  "anc",
			Biaya:     120000,
			Deskripsi: "Pemeriksaan USG dasar pemantauan kantung kehamilan, detak janin, plasenta, dan air ketuban",
		},
		{
			Nama:      "Suntik KB 1 Bulan",
			Kategori:  "kb",
			Biaya:     35000,
			Deskripsi: "Pelayanan KB suntik kombinasi hormonal 1 bulan (Cyclofem)",
		},
		{
			Nama:      "Suntik KB 3 Bulan",
			Kategori:  "kb",
			Biaya:     30000,
			Deskripsi: "Pelayanan KB suntik progestin 3 bulan aman untuk ibu menyusui (Depo Provera)",
		},
		{
			Nama:      "Pemasangan / Pelepasan IUD",
			Kategori:  "kb",
			Biaya:     150000,
			Deskripsi: "Tindakan pemasangan atau pelepasan alat kontrasepsi dalam rahim (AKDR / Copper T)",
		},
		{
			Nama:      "Pemasangan Implan KB (Susuk)",
			Kategori:  "kb",
			Biaya:     250000,
			Deskripsi: "Pemasangan alat kontrasepsi bawah kulit 1 atau 2 batang",
		},
		{
			Nama:      "Pelepasan Implan KB",
			Kategori:  "kb",
			Biaya:     175000,
			Deskripsi: "Tindakan pengangkatan / pelepasan batang susuk implan KB",
		},
		{
			Nama:      "Imunisasi Dasar Bayi & Balita",
			Kategori:  "imunisasi",
			Biaya:     40000,
			Deskripsi: "Layanan vaksinasi dasar sesuai jadwal Kemenkes (HB-0, BCG, Polio)",
		},
		{
			Nama:      "Imunisasi Lanjutan (DPT-HB-Hib)",
			Kategori:  "imunisasi",
			Biaya:     60000,
			Deskripsi: "Vaksinasi pentavalen pencegah Difteri, Pertusis, Tetanus, Hepatitis B, dan Hib",
		},
		{
			Nama:      "Imunisasi Campak / MR",
			Kategori:  "imunisasi",
			Biaya:     50000,
			Deskripsi: "Imunisasi pencegahan penyakit Campak dan Rubella pada anak",
		},
		{
			Nama:      "Pemeriksaan Umum & Konsultasi",
			Kategori:  "umum",
			Biaya:     35000,
			Deskripsi: "Pemeriksaan keluhan kesehatan umum dewasa/anak dan diagnosa awal",
		},
		{
			Nama:      "Perawatan Luka / Tindakan Kebidanan",
			Kategori:  "tindakan",
			Biaya:     50000,
			Deskripsi: "Tindakan medis minor, hecting perineum, ganti perban, atau perawatan luka",
		},
		{
			Nama:      "Pemeriksaan Masa Nifas (PNC Lengkap)",
			Kategori:  "tindakan",
			Biaya:     60000,
			Deskripsi: "Observasi involusi uteri, pengeluaran lokhia, pemantauan payudara, dan konseling laktasi",
		},
		{
			Nama:      "Perawatan Tali Pusat & Pijat Bayi",
			Kategori:  "tindakan",
			Biaya:     45000,
			Deskripsi: "Perawatan tali pusat steril dan stimulasi relaksasi tumbuh kembang bayi sehat",
		},
		{
			Nama:      "Persalinan Normal Bidan (Pervaginam)",
			Kategori:  "persalinan",
			Biaya:     1500000,
			Deskripsi: "Paket pertolongan persalinan normal 24 jam termasuk observasi nifas, injeksi vitamin K, dan HB-0 bayi",
		},
		{
			Nama:      "Cek Laboratorium Sederhana (HB / Goldar)",
			Kategori:  "umum",
			Biaya:     25000,
			Deskripsi: "Pemeriksaan skrining kadar hemoglobin ibu hamil dan konfirmasi golongan darah",
		},
		{
			Nama:      "Tes Kehamilan Cepat (PP Test HCG)",
			Kategori:  "umum",
			Biaya:     20000,
			Deskripsi: "Uji urin strip akurat untuk deteksi dini kehamilan",
		},
	}

	for _, t := range tarifs {
		var existingID int
		err := db.QueryRow("SELECT id FROM tarif_layanan WHERE nama_layanan = ?", t.Nama).Scan(&existingID)
		if err == sql.ErrNoRows {
			_, err = db.Exec(`
				INSERT INTO tarif_layanan (nama_layanan, kategori, biaya, deskripsi, is_aktif)
				VALUES (?, ?, ?, ?, 1)
			`, t.Nama, t.Kategori, t.Biaya, t.Deskripsi)
			if err != nil {
				return fmt.Errorf("failed to insert tarif %s: %w", t.Nama, err)
			}
		} else if err == nil {
			// Update to keep updated
			_, _ = db.Exec(`
				UPDATE tarif_layanan 
				SET kategori = ?, biaya = ?, deskripsi = ?, is_aktif = 1 
				WHERE id = ?
			`, t.Kategori, t.Biaya, t.Deskripsi, existingID)
		} else {
			return fmt.Errorf("failed querying tarif %s: %w", t.Nama, err)
		}
	}

	log.Printf(" Master tarif layanan berhasil disemai (%d layanan)", len(tarifs))
	return nil
}

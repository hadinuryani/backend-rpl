package seeder

import (
	"database/sql"
	"fmt"
	"log"
)

// SeedPengaturan seeds default clinic configuration and settings.
func SeedPengaturan(db *sql.DB) error {
	settings := []struct {
		Key   string
		Value string
	}{
		{"nama_klinik", "Klinik Pratama & Bersalin Indah Care"},
		{"alamat_klinik", "Jl. Raya Sehat No. 88, Kemang, Jakarta Selatan"},
		{"no_telp_klinik", "081234567890"},
		{"jam_kontrol", "08:00 - 20:00"},
		{"waktu_pengingat", "08:00"},
		{"running_text_antrian", "Selamat Datang di Praktik Mandiri Bidan & Klinik Indah Care Plus. Melayani Pemeriksaan Kehamilan (ANC), Persalinan 24 Jam, KB, Imunisasi, dan Pengobatan Umum."},
		{"suara_loket_nama", "Ruang Periksa Bidan"},
		{"suara_aktif", "true"},
	}

	stmt, err := db.Prepare(`
		INSERT INTO pengaturan (kunci, nilai) VALUES (?, ?)
		ON DUPLICATE KEY UPDATE nilai = VALUES(nilai)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement for pengaturan: %w", err)
	}
	defer stmt.Close()

	for _, s := range settings {
		if _, err := stmt.Exec(s.Key, s.Value); err != nil {
			return fmt.Errorf("failed to seed setting %s: %w", s.Key, err)
		}
	}

	log.Printf(" Pengaturan klinik berhasil disemai (%d pengaturan)", len(settings))
	return nil
}

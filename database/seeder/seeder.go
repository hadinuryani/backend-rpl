package seeder

import (
	"database/sql"
	"fmt"
	"log"
)

// SeedAll executes all clinic seeders in proper relational dependency order.
func SeedAll(db *sql.DB, forceFresh bool) error {
	log.Println("==================================================")
	log.Println("🌱 MEMULAI PROSES SEEDING DATABASE KLINIK IC+ ...")
	log.Println("==================================================")

	// 1. Pengaturan Klinik
	if err := SeedPengaturan(db); err != nil {
		return fmt.Errorf("gagal seeding pengaturan: %w", err)
	}

	// 2. Akun Bidan & Pasien
	if err := SeedUsers(db); err != nil {
		return fmt.Errorf("gagal seeding users: %w", err)
	}

	// 3. Master Tarif Layanan
	if err := SeedTarif(db); err != nil {
		return fmt.Errorf("gagal seeding tarif layanan: %w", err)
	}

	// 4. Master Obat & Stok Inventori
	if err := SeedInventori(db, forceFresh); err != nil {
		return fmt.Errorf("gagal seeding inventori: %w", err)
	}

	// Report Summary
	var uCount, pCount, bCount, oCount, iCount, tCount int
	_ = db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&uCount)
	_ = db.QueryRow(`SELECT COUNT(*) FROM pasien`).Scan(&pCount)
	_ = db.QueryRow(`SELECT COUNT(*) FROM bidan`).Scan(&bCount)
	_ = db.QueryRow(`SELECT COUNT(*) FROM obat`).Scan(&oCount)
	_ = db.QueryRow(`SELECT COUNT(*) FROM inventori`).Scan(&iCount)
	_ = db.QueryRow(`SELECT COUNT(*) FROM tarif_layanan`).Scan(&tCount)

	log.Println("--------------------------------------------------")
	log.Println("✨ SEEDING DATABASE SELESAI DENGAN SUKSES!")
	log.Printf("• Total Users       : %d (Bidan: %d, Pasien: %d)", uCount, bCount, pCount)
	log.Printf("• Total Tarif Layanan: %d jenis layanan", tCount)
	log.Printf("• Total Master Obat : %d obat & BHP", oCount)
	log.Printf("• Total Inventori   : %d item stok aktif", iCount)
	log.Println("==================================================")

	return nil
}

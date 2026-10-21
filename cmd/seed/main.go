package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"

	"ic-plus-backend/config"
	"ic-plus-backend/database/seeder"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	var (
		flagFresh     = flag.Bool("fresh", false, "Reset master obat dan inventori sebelum menyemai ulang (tetap aman bagi rekam medis)")
		flagAll       = flag.Bool("all", false, "Semai semua data klinik (pengaturan, users, tarif, inventori)")
		flagUsers     = flag.Bool("users", false, "Hanya semai akun bidan dan pasien contoh")
		flagTarif     = flag.Bool("tarif", false, "Hanya semai master tarif layanan klinik")
		flagInventory = flag.Bool("inventory", false, "Hanya semai master obat dan stok inventori klinik")
		flagSettings  = flag.Bool("settings", false, "Hanya semai pengaturan klinik")
		flagHelp      = flag.Bool("help", false, "Tampilkan bantuan penggunaan seeder")
	)
	flag.Parse()

	if *flagHelp {
		printUsage()
		return
	}

	cfg := config.GetConfig()
	log.Println("🔌 Menghubungkan ke database:", cfg.DatabaseURL)

	db, err := sql.Open("mysql", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Gagal membuka koneksi database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Gagal melakukan ping ke database: %v", err)
	}

	// If no specific flag is given or -all is explicitly specified, run everything
	if !*flagUsers && !*flagTarif && !*flagInventory && !*flagSettings {
		*flagAll = true
	}

	if *flagAll {
		if err := seeder.SeedAll(db, *flagFresh); err != nil {
			log.Fatalf("❌ Seeder gagal: %v", err)
		}
		return
	}

	if *flagSettings {
		if err := seeder.SeedPengaturan(db); err != nil {
			log.Fatalf("❌ Seeder pengaturan gagal: %v", err)
		}
	}

	if *flagUsers {
		if err := seeder.SeedUsers(db); err != nil {
			log.Fatalf("❌ Seeder users gagal: %v", err)
		}
	}

	if *flagTarif {
		if err := seeder.SeedTarif(db); err != nil {
			log.Fatalf("❌ Seeder tarif gagal: %v", err)
		}
	}

	if *flagInventory {
		if err := seeder.SeedInventori(db, *flagFresh); err != nil {
			log.Fatalf("❌ Seeder inventori gagal: %v", err)
		}
	}

	log.Println(" Selesai menjalankan seeder terpilih.")
}

func printUsage() {
	fmt.Print(`
IC+ Clinic Database Seeder CLI
==============================
Penggunaan:
  go run cmd/seed/main.go [options]

Opsi Flag:
  -all          Semai semua data klinik (Default)
  -fresh        Reset master obat & inventori secara aman (mempertahankan relasi rekam medis)
  -users        Hanya semai akun bidan dan pasien contoh
  -tarif        Hanya semai master tarif layanan klinik
  -inventory    Hanya semai master obat dan inventori
  -settings     Hanya semai pengaturan klinik
  -help         Tampilkan petunjuk penggunaan

Contoh:
  go run cmd/seed/main.go
  go run cmd/seed/main.go -inventory -fresh
  go run cmd/seed/main.go -tarif
`)
}

package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"ic-plus-backend/config"
	"ic-plus-backend/database"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	cmd := strings.ToLower(os.Args[1])

	switch cmd {
	case "up":
		runUp()
	case "down", "rollback":
		runRollback()
	case "status":
		runStatus()
	case "create":
		if len(os.Args) < 3 {
			log.Fatal("❌ Harap berikan nama migration. Contoh: go run cmd/migration/main.go create create_jadwal_dokter")
		}
		createMigration(os.Args[2])
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Printf("❌ Perintah tidak dikenal: %s\n", cmd)
		printUsage()
	}
}

func getDB() (*sql.DB, func()) {
	cfg := config.GetConfig()
	db, err := sql.Open("mysql", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Gagal membuka koneksi database: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}
	return db, func() { db.Close() }
}

func runUp() {
	log.Println("🚀 Menjalankan migrasi database (UP)...")
	db, cleanup := getDB()
	defer cleanup()

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("❌ Migrasi gagal: %v", err)
	}
	log.Println(" Migrasi database selesai dan berhasil!")
}

func runRollback() {
	log.Println("⏪ Membatalkan migrasi database terakhir (ROLLBACK / DOWN)...")
	db, cleanup := getDB()
	defer cleanup()

	if err := database.RollbackLast(db); err != nil {
		log.Fatalf("❌ Rollback gagal: %v", err)
	}
	log.Println(" Rollback migrasi berhasil diselesaikan.")
}

func runStatus() {
	log.Println("📊 Mengecek status migrasi database...")
	db, cleanup := getDB()
	defer cleanup()

	statuses, err := database.GetMigrationStatus(db)
	if err != nil {
		log.Fatalf("❌ Gagal membaca status migrasi: %v", err)
	}

	fmt.Println("\n==========================================================================================")
	fmt.Printf("%-8s | %-50s | %-20s\n", "STATUS", "MIGRATION VERSION", "APPLIED AT")
	fmt.Println("------------------------------------------------------------------------------------------")

	var appliedCount, pendingCount int
	for _, s := range statuses {
		statusStr := "❌ PENDING"
		appliedAtStr := "-"
		if s.Applied {
			statusStr = " APPLIED"
			appliedAtStr = s.AppliedAt
			appliedCount++
		} else {
			pendingCount++
		}
		fmt.Printf("%-8s | %-50s | %-20s\n", statusStr, s.Version, appliedAtStr)
	}
	fmt.Println("==========================================================================================")
	fmt.Printf("Total: %d migration(s) | Applied: %d | Pending: %d\n\n", len(statuses), appliedCount, pendingCount)
}

func createMigration(name string) {
	// Normalize name
	name = strings.TrimSpace(strings.ToLower(name))
	name = regexp.MustCompile(`[^a-z0-9_]+`).ReplaceAllString(name, "_")
	name = strings.Trim(name, "_")

	migrationsDir := "database/migrations"
	// Check if running from nested directory
	if _, err := os.Stat(migrationsDir); os.IsNotExist(err) {
		migrationsDir = "../database/migrations"
	}
	if _, err := os.Stat(migrationsDir); os.IsNotExist(err) {
		migrationsDir = "../../database/migrations"
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		log.Fatalf("❌ Gagal membaca direktori migrations (%s): %v", migrationsDir, err)
	}

	var maxNum int
	re := regexp.MustCompile(`^(\d+)`)
	for _, entry := range entries {
		match := re.FindStringSubmatch(entry.Name())
		if len(match) > 1 {
			num, _ := strconv.Atoi(match[1])
			if num > maxNum {
				maxNum = num
			}
		}
	}

	nextNum := maxNum + 1
	upFileName := fmt.Sprintf("%06d_%s.up.sql", nextNum, name)
	downFileName := fmt.Sprintf("%06d_%s.down.sql", nextNum, name)

	upPath := filepath.Join(migrationsDir, upFileName)
	downPath := filepath.Join(migrationsDir, downFileName)

	upContent := fmt.Sprintf("-- Migration UP: %06d_%s\n-- Tulis pernyataan SQL Anda di sini\n", nextNum, name)
	downContent := fmt.Sprintf("-- Migration DOWN: %06d_%s\n-- Tulis pernyataan rollback SQL Anda di sini\n", nextNum, name)

	if err := os.WriteFile(upPath, []byte(upContent), 0644); err != nil {
		log.Fatalf("❌ Gagal membuat file migration up: %v", err)
	}
	if err := os.WriteFile(downPath, []byte(downContent), 0644); err != nil {
		log.Fatalf("❌ Gagal membuat file migration down: %v", err)
	}

	fmt.Printf("\n✨ File migrasi baru berhasil dibuat:\n  • UP  : %s\n  • DOWN: %s\n\n", upPath, downPath)
}

func printUsage() {
	fmt.Print(`
IC+ Clinic Database Migration CLI
=================================
Penggunaan:
  go run cmd/migration/main.go [command]

Daftar Perintah:
  up                Jalankan semua migrasi yang belum diaplikasikan ke database
  down / rollback   Batalkan (rollback) 1 migrasi terakhir yang diaplikasikan
  status            Tampilkan tabel status seluruh file migrasi (Applied vs Pending)
  create <nama>     Buat file template migrasi baru (*.up.sql dan *.down.sql)
  help              Tampilkan bantuan perintah ini

Contoh:
  go run cmd/migration/main.go status
  go run cmd/migration/main.go up
  go run cmd/migration/main.go rollback
  go run cmd/migration/main.go create tambah_kolom_pasien
`)
}

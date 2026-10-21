package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB

// Connect initializes the MySQL connection pool using the given DSN (Data Source Name).
func Connect(dsn string) error {
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL (DSN) is empty")
	}

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	// Verify connection
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// Run database migrations
	if err := AutoMigrate(db); err != nil {
		return fmt.Errorf("database migration failed: %w", err)
	}

	// Auto-seed default Bidan account if not exists
	var bidanCount int
	_ = db.QueryRow(`SELECT COUNT(*) FROM users WHERE role = 'bidan'`).Scan(&bidanCount)
	if bidanCount == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte("bidan123"), 12)
		if err == nil {
			res, err := db.Exec(`INSERT INTO users (email, password_hash, role) VALUES (?, ?, 'bidan')`, "bidan@ic-plus.com", string(hash))
			if err == nil {
				bidanUserID, _ := res.LastInsertId()
				resBidan, err := db.Exec(`INSERT INTO bidan (user_id, nama_lengkap, no_str, no_wa) VALUES (?, ?, ?, ?)`,
					bidanUserID, "Bidan Indah, S.Tr.Keb", "STR-1234567890", "081234567890")
				if err == nil {
					bidanID, _ := resBidan.LastInsertId()
					_, _ = db.Exec(`INSERT INTO klinik_status (bidan_id, status, catatan) VALUES (?, 'buka', 'Klinik buka melayani pemeriksaan rutin')`, bidanID)
				}
				log.Println("Seeded default Bidan account: bidan@ic-plus.com / bidan123")
			}
		}
	}

	// Auto-seed default Pasien account if not exists
	var pasienCount int
	_ = db.QueryRow(`SELECT COUNT(*) FROM users WHERE email = 'pasien1@gmail.com'`).Scan(&pasienCount)
	if pasienCount == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte("pasien123"), 12)
		if err == nil {
			res, err := db.Exec(`INSERT INTO users (email, password_hash, role) VALUES (?, ?, 'pasien')`, "pasien1@gmail.com", string(hash))
			if err == nil {
				pasienUserID, _ := res.LastInsertId()
				_, _ = db.Exec(`INSERT INTO pasien (user_id, nama_lengkap, tanggal_lahir, jenis_kelamin, alamat, no_wa, golongan_darah) VALUES (?, ?, ?, ?, ?, ?, ?)`,
					pasienUserID, "Siti Nurhaliza", "1996-08-15", "perempuan", "Jl. Melati No. 12, Jakarta", "081298765432", "O")
				log.Println("Seeded default Pasien account: pasien1@gmail.com / pasien123")
			}
		}
	}

	log.Println("Database connected successfully (MySQL)")
	return nil
}

// GetDB returns the current database connection pool.
func GetDB() *sql.DB {
	return db
}

// Close gracefully shuts down the connection pool.
func Close() {
	if db != nil {
		db.Close()
		log.Println("🔌 Database connection closed")
	}
}

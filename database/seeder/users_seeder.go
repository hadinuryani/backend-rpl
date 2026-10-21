package seeder

import (
	"database/sql"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// SeedUsers seeds default Bidan and representative sample patients idempotently.
func SeedUsers(db *sql.DB) error {
	// 1. Seed Bidan Indah
	var bidanUserID int64
	err := db.QueryRow(`SELECT id FROM users WHERE email = ?`, "bidan@ic-plus.com").Scan(&bidanUserID)
	if err == sql.ErrNoRows {
		hash, err := bcrypt.GenerateFromPassword([]byte("bidan123"), 12)
		if err != nil {
			return fmt.Errorf("failed to hash password for bidan: %w", err)
		}
		res, err := db.Exec(`INSERT INTO users (email, password_hash, role) VALUES (?, ?, 'bidan')`, "bidan@ic-plus.com", string(hash))
		if err != nil {
			return fmt.Errorf("failed to insert bidan user: %w", err)
		}
		bidanUserID, _ = res.LastInsertId()

		resBidan, err := db.Exec(`INSERT INTO bidan (user_id, nama_lengkap, no_str, no_wa) VALUES (?, ?, ?, ?)`,
			bidanUserID, "Bidan Indah, S.Tr.Keb", "STR-1234567890", "081234567890")
		if err != nil {
			return fmt.Errorf("failed to insert bidan profile: %w", err)
		}
		bidanID, _ := resBidan.LastInsertId()

		_, _ = db.Exec(`INSERT INTO klinik_status (bidan_id, status, catatan) VALUES (?, 'buka', 'Klinik buka melayani pemeriksaan rutin dan persalinan 24 jam')`, bidanID)
		log.Println(" Seeded Bidan: bidan@ic-plus.com / bidan123 (Bidan Indah, S.Tr.Keb)")
	} else if err != nil {
		return fmt.Errorf("failed checking bidan user: %w", err)
	} else {
		// Ensure bidan profile exists
		var bID int
		_ = db.QueryRow(`SELECT id FROM bidan WHERE user_id = ?`, bidanUserID).Scan(&bID)
		if bID == 0 {
			resBidan, _ := db.Exec(`INSERT INTO bidan (user_id, nama_lengkap, no_str, no_wa) VALUES (?, ?, ?, ?)`,
				bidanUserID, "Bidan Indah, S.Tr.Keb", "STR-1234567890", "081234567890")
			if resBidan != nil {
				bidanID, _ := resBidan.LastInsertId()
				_, _ = db.Exec(`INSERT INTO klinik_status (bidan_id, status, catatan) VALUES (?, 'buka', 'Klinik buka melayani pemeriksaan')`, bidanID)
			}
		}
	}

	// 2. Seed Sample Patients
	type SamplePasien struct {
		Email          string
		Password       string
		Nama           string
		NoRM           string
		NIK            string
		TanggalLahir   string
		JenisKelamin   string
		KategoriPasien string
		Alamat         string
		NoWA           string
		GolDarah       string
		IsHamil        int
	}

	pasiens := []SamplePasien{
		{
			Email:          "pasien1@gmail.com",
			Password:       "pasien123",
			Nama:           "Siti Nurhaliza",
			NoRM:           "RM-00001",
			NIK:            "3171015508960001",
			TanggalLahir:   "1996-08-15",
			JenisKelamin:   "perempuan",
			KategoriPasien: "umum",
			Alamat:         "Jl. Melati No. 12, Kemang, Jakarta Selatan",
			NoWA:           "081298765432",
			GolDarah:       "O",
			IsHamil:        1,
		},
		{
			Email:          "dewi.lestari@gmail.com",
			Password:       "pasien123",
			Nama:           "Dewi Lestari",
			NoRM:           "RM-00002",
			NIK:            "3171014804940002",
			TanggalLahir:   "1994-04-20",
			JenisKelamin:   "perempuan",
			KategoriPasien: "bpjs",
			Alamat:         "Jl. Cendrawasih No. 5, Kebayoran Baru, Jakarta Selatan",
			NoWA:           "081388776655",
			GolDarah:       "A",
			IsHamil:        0,
		},
		{
			Email:          "rina.kartika@gmail.com",
			Password:       "pasien123",
			Nama:           "Rina Kartika",
			NoRM:           "RM-00003",
			NIK:            "3171026011980003",
			TanggalLahir:   "1998-11-20",
			JenisKelamin:   "perempuan",
			KategoriPasien: "umum",
			Alamat:         "Jl. Mawar Indah Blok B3, Pasar Minggu, Jakarta Selatan",
			NoWA:           "085711223344",
			GolDarah:       "B",
			IsHamil:        0,
		},
	}

	for _, p := range pasiens {
		var uID int64
		err := db.QueryRow(`SELECT id FROM users WHERE email = ?`, p.Email).Scan(&uID)
		if err == sql.ErrNoRows {
			hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), 12)
			if err != nil {
				return fmt.Errorf("failed to hash password for %s: %w", p.Email, err)
			}
			res, err := db.Exec(`INSERT INTO users (email, password_hash, role) VALUES (?, ?, 'pasien')`, p.Email, string(hash))
			if err != nil {
				return fmt.Errorf("failed to insert user %s: %w", p.Email, err)
			}
			uID, _ = res.LastInsertId()

			_, err = db.Exec(`
				INSERT INTO pasien (user_id, no_rm, nama_lengkap, nik, tanggal_lahir, jenis_kelamin, kategori_pasien, alamat, no_wa, golongan_darah, is_hamil)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			`, uID, p.NoRM, p.Nama, p.NIK, p.TanggalLahir, p.JenisKelamin, p.KategoriPasien, p.Alamat, p.NoWA, p.GolDarah, p.IsHamil)
			if err != nil {
				return fmt.Errorf("failed to insert patient %s: %w", p.Nama, err)
			}
			log.Printf(" Seeded Pasien: %s (%s, No. RM: %s)", p.Email, p.Nama, p.NoRM)
		} else if err == nil {
			// Ensure patient row exists for user and update NoRM/NIK if blank
			_, _ = db.Exec(`
				UPDATE pasien 
				SET no_rm = COALESCE(NULLIF(no_rm, ''), ?),
				    nik = COALESCE(NULLIF(nik, ''), ?),
				    kategori_pasien = COALESCE(NULLIF(kategori_pasien, ''), ?)
				WHERE user_id = ?
			`, p.NoRM, p.NIK, p.KategoriPasien, uID)
		}
	}

	return nil
}

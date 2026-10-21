package seeder

import (
	"database/sql"
	"fmt"
	"log"
)

// ObatSeedItem represents a predefined master medicine or medical consumable item.
type ObatSeedItem struct {
	Nama       string
	Kategori   string
	Satuan     string
	StokMin    int
	HargaJual  float64
	StokAwal   int
	Batch      string
	Kadaluarsa string
}

// SeedInventori seeds master medicine data and initial inventory idempotently.
// If forceFresh is true, it safely cleans unreferenced stock history without breaking rekam medis.
func SeedInventori(db *sql.DB, forceFresh bool) error {
	// 1. Get an active Bidan ID for stock history tracking
	var bidanID int
	err := db.QueryRow(`SELECT id FROM bidan ORDER BY id ASC LIMIT 1`).Scan(&bidanID)
	if err != nil {
		return fmt.Errorf("tidak ditemukan profil bidan aktif untuk riwayat stok: %w", err)
	}

	// 2. Handle forceFresh safely
	if forceFresh {
		var resepCount int
		_ = db.QueryRow(`SELECT COUNT(*) FROM detail_resep`).Scan(&resepCount)
		if resepCount > 0 {
			log.Printf("⚠️ Terdapat %d data resep medis di database — mode fresh mempertahankan relasi medis pasien dan merefresh jumlah stok inventori secara aman.", resepCount)
		} else {
			_, _ = db.Exec(`DELETE FROM riwayat_stok`)
			_, _ = db.Exec(`DELETE FROM inventori`)
			_, _ = db.Exec(`DELETE FROM obat`)
			_, _ = db.Exec(`ALTER TABLE obat AUTO_INCREMENT = 1`)
			_, _ = db.Exec(`ALTER TABLE inventori AUTO_INCREMENT = 1`)
			log.Println(" Reset master obat & inventori bersih berhasil dijalankan.")
		}
	}

	// 3. Complete Clinical Medicine & Supply Inventory Dataset
	items := []ObatSeedItem{
		// === VITAMIN & SUPLEMEN KEHAMILAN ===
		{"Asam Folat 400 mcg", "Vitamin & Suplemen", "tablet", 50, 1500, 120, "BTH-202610-001", "2028-06-30"},
		{"Asam Folat 1 mg", "Vitamin & Suplemen", "tablet", 50, 2000, 100, "BTH-202610-002", "2028-06-30"},
		{"Tablet Tambah Darah (Fe) 60 mg", "Vitamin & Suplemen", "tablet", 100, 1000, 250, "BTH-202610-003", "2028-05-31"},
		{"Ferrous Sulfate 300 mg", "Vitamin & Suplemen", "tablet", 50, 1500, 100, "BTH-202610-004", "2028-04-30"},
		{"Kalsium Laktat 500 mg", "Vitamin & Suplemen", "tablet", 50, 1500, 150, "BTH-202610-005", "2028-06-30"},
		{"Calcium Carbonate 500 mg", "Vitamin & Suplemen", "tablet", 50, 2000, 80, "BTH-202610-006", "2028-08-31"},
		{"Vitamin B6 (Pyridoxine) 10 mg", "Vitamin & Suplemen", "tablet", 30, 1000, 100, "BTH-202610-007", "2028-03-31"},
		{"Vitamin B12 50 mcg", "Vitamin & Suplemen", "tablet", 30, 1000, 80, "BTH-202610-008", "2028-03-31"},
		{"Vitamin C 500 mg", "Vitamin & Suplemen", "tablet", 30, 2500, 100, "BTH-202610-009", "2028-09-30"},
		{"Vitamin D3 1000 IU", "Vitamin & Suplemen", "tablet", 30, 3500, 60, "BTH-202610-010", "2028-07-31"},
		{"Vitamin K1 Injeksi 1 mg/0.5ml", "Vitamin & Suplemen", "ampul", 30, 18000, 50, "BTH-202610-011", "2028-02-28"},
		{"Multivitamin Ibu Hamil (Obimin AF)", "Vitamin & Suplemen", "kaplet", 50, 4500, 100, "BTH-202610-012", "2028-06-30"},
		{"DHA Omega-3 Fish Oil 500 mg", "Vitamin & Suplemen", "softgel", 30, 5000, 60, "BTH-202610-013", "2028-05-31"},
		{"Zinc 20 mg", "Vitamin & Suplemen", "tablet", 30, 2000, 80, "BTH-202610-014", "2028-04-30"},

		// === OBAT ANTI MUAL & MUNTAH (ANTIEMETIK) ===
		{"Ondansetron 4 mg", "Antiemetik", "tablet", 20, 5000, 50, "BTH-202610-015", "2028-04-30"},
		{"Domperidone 10 mg", "Antiemetik", "tablet", 20, 2500, 60, "BTH-202610-016", "2028-05-31"},
		{"Metoclopramide 10 mg", "Antiemetik", "tablet", 20, 1500, 50, "BTH-202610-017", "2028-03-31"},
		{"Dimenhidrinat 50 mg", "Antiemetik", "tablet", 20, 1500, 40, "BTH-202610-018", "2028-03-31"},

		// === OBAT ANALGESIK & ANTIPIRETIK ===
		{"Paracetamol 500 mg", "Analgesik & Antipiretik", "tablet", 100, 1000, 200, "BTH-202610-019", "2028-10-31"},
		{"Paracetamol Sirup 120 mg/5ml", "Analgesik & Antipiretik", "botol", 20, 12000, 30, "BTH-202610-020", "2028-08-31"},
		{"Ibuprofen 400 mg", "Analgesik & Antipiretik", "tablet", 30, 2000, 60, "BTH-202610-021", "2028-07-31"},
		{"Asam Mefenamat 500 mg", "Analgesik & Antipiretik", "kaplet", 30, 2500, 100, "BTH-202610-022", "2028-09-30"},

		// === OBAT ANTIHIPERTENSI & PRE-EKLAMPSIA ===
		{"Nifedipine 10 mg", "Antihipertensi", "tablet", 20, 2500, 50, "BTH-202610-023", "2028-06-30"},
		{"Methyldopa 250 mg", "Antihipertensi", "tablet", 30, 4500, 60, "BTH-202610-024", "2028-06-30"},
		{"MgSO4 (Magnesium Sulfat) 20% Injeksi", "Antihipertensi", "vial", 20, 25000, 30, "BTH-202610-025", "2028-01-31"},
		{"MgSO4 (Magnesium Sulfat) 40% Injeksi", "Antihipertensi", "vial", 15, 30000, 25, "BTH-202610-026", "2028-01-31"},

		// === OBAT UTEROTONIKA (KONTRAKSI RAHIM) ===
		{"Oksitosin Injeksi 10 IU/ml", "Uterotonika", "ampul", 30, 25000, 80, "BTH-202610-027", "2028-05-31"},
		{"Misoprostol 200 mcg", "Uterotonika", "tablet", 20, 15000, 30, "BTH-202610-028", "2028-04-30"},
		{"Methylergometrine 0.2 mg Tablet", "Uterotonika", "tablet", 20, 3500, 50, "BTH-202610-029", "2028-06-30"},
		{"Methylergometrine 0.2 mg Injeksi", "Uterotonika", "ampul", 20, 22000, 40, "BTH-202610-030", "2028-05-31"},

		// === ANTIBIOTIK ===
		{"Amoxicillin 500 mg", "Antibiotik", "kapsul", 50, 2000, 150, "BTH-202610-031", "2028-07-31"},
		{"Amoxicillin Sirup 125 mg/5ml", "Antibiotik", "botol", 15, 14000, 30, "BTH-202610-032", "2028-04-30"},
		{"Ampicillin Injeksi 1 g", "Antibiotik", "vial", 15, 28000, 25, "BTH-202610-033", "2028-03-31"},
		{"Cefadroxil 500 mg", "Antibiotik", "kapsul", 30, 3500, 80, "BTH-202610-034", "2028-08-31"},
		{"Cefixime 100 mg", "Antibiotik", "kapsul", 20, 6000, 50, "BTH-202610-035", "2028-08-31"},
		{"Ceftriaxone Injeksi 1 g", "Antibiotik", "vial", 10, 45000, 20, "BTH-202610-036", "2028-02-28"},
		{"Metronidazole 500 mg", "Antibiotik", "tablet", 30, 2000, 60, "BTH-202610-037", "2028-06-30"},
		{"Eritromisin 500 mg", "Antibiotik", "tablet", 20, 3500, 40, "BTH-202610-038", "2028-05-31"},

		// === ANTIJAMUR & KESEHATAN REPRODUKSI ===
		{"Fluconazole 150 mg", "Antijamur", "kapsul", 10, 18000, 25, "BTH-202610-039", "2028-06-30"},
		{"Nystatin Oral Drop 100.000 IU/ml", "Antijamur", "botol", 10, 25000, 20, "BTH-202610-040", "2028-04-30"},
		{"Miconazole Krim 2%", "Antijamur", "tube", 10, 12000, 25, "BTH-202610-041", "2028-07-31"},
		{"Clotrimazole Ovula 200 mg", "Antijamur", "ovula", 10, 22000, 20, "BTH-202610-042", "2028-05-31"},

		// === SALURAN CERNA ===
		{"Antasida DOEN", "Saluran Cerna", "tablet", 30, 1000, 100, "BTH-202610-043", "2028-08-31"},
		{"Antasida Sirup", "Saluran Cerna", "botol", 15, 12000, 30, "BTH-202610-044", "2028-07-31"},
		{"Ranitidine 150 mg", "Saluran Cerna", "tablet", 20, 2000, 60, "BTH-202610-045", "2028-06-30"},
		{"Omeprazole 20 mg", "Saluran Cerna", "kapsul", 20, 3000, 60, "BTH-202610-046", "2028-09-30"},
		{"Oralit (ORS)", "Saluran Cerna", "sachet", 50, 1500, 100, "BTH-202610-047", "2028-11-30"},

		// === ANTIHISTAMIN & BATUK ===
		{"Cetirizine 10 mg", "Antihistamin", "tablet", 20, 2000, 80, "BTH-202610-048", "2028-09-30"},
		{"Chlorpheniramine Maleate (CTM) 4 mg", "Antihistamin", "tablet", 30, 1000, 100, "BTH-202610-049", "2028-08-31"},
		{"Dexamethasone 0.5 mg", "Antihistamin", "tablet", 20, 1500, 60, "BTH-202610-050", "2028-06-30"},
		{"Ambroxol 30 mg", "Batuk & Saluran Napas", "tablet", 30, 1500, 80, "BTH-202610-051", "2028-07-31"},
		{"Ambroxol Sirup 15 mg/5ml", "Batuk & Saluran Napas", "botol", 15, 12000, 25, "BTH-202610-052", "2028-05-31"},

		// === ANTISEPTIK & TOPIKAL ===
		{"Povidone Iodine 10% (Betadine) 60 ml", "Antiseptik & Topikal", "botol", 15, 15000, 40, "BTH-202610-053", "2028-10-31"},
		{"Alkohol 70% 300 ml", "Antiseptik & Topikal", "botol", 20, 16000, 50, "BTH-202610-054", "2028-12-31"},
		{"Gentamicin Salep 0.1%", "Antiseptik & Topikal", "tube", 15, 12000, 30, "BTH-202610-055", "2028-07-31"},
		{"Bioplacenton Gel", "Antiseptik & Topikal", "tube", 10, 28000, 25, "BTH-202610-056", "2028-06-30"},
		{"Kasa Steril 16x16 cm", "Antiseptik & Topikal", "pack", 30, 8000, 60, "BTH-202610-057", "2028-12-31"},

		// === CAIRAN INFUS & ANESTESI ===
		{"Ringer Laktat (RL) Infus 500 ml", "Cairan Infus", "botol", 20, 18000, 40, "BTH-202610-058", "2028-10-31"},
		{"NaCl 0.9% Infus 500 ml", "Cairan Infus", "botol", 20, 18000, 40, "BTH-202610-059", "2028-10-31"},
		{"Dextrose 5% Infus 500 ml", "Cairan Infus", "botol", 15, 18000, 25, "BTH-202610-060", "2028-09-30"},
		{"Lidocaine HCl 2% Injeksi", "Anestesi Lokal", "ampul", 20, 15000, 50, "BTH-202610-061", "2028-06-30"},
		{"Lidocaine + Epinefrin Injeksi", "Anestesi Lokal", "ampul", 15, 18000, 30, "BTH-202610-062", "2028-06-30"},

		// === KONTRASEPSI (KB) ===
		{"Pil KB Kombinasi (Levonorgestrel + EE)", "Kontrasepsi", "strip", 30, 15000, 60, "BTH-202610-063", "2028-08-31"},
		{"Pil KB Progestin Only (Minipil)", "Kontrasepsi", "strip", 20, 18000, 40, "BTH-202610-064", "2028-07-31"},
		{"Suntik KB 1 Bulan (Cyclofem)", "Kontrasepsi", "vial", 30, 25000, 60, "BTH-202610-065", "2028-09-30"},
		{"Suntik KB 3 Bulan (Depo Provera)", "Kontrasepsi", "vial", 30, 20000, 80, "BTH-202610-066", "2028-09-30"},
		{"IUD Copper T (AKDR)", "Kontrasepsi", "pcs", 10, 120000, 20, "BTH-202610-067", "2028-12-31"},
		{"Implant KB (Implanon/Nexplanon)", "Kontrasepsi", "set", 10, 220000, 15, "BTH-202610-068", "2028-12-31"},

		// === OBAT & VAKSIN NEONATUS (BAYI BARU LAHIR) ===
		{"Salep Mata Chloramphenicol 1%", "Obat Neonatus", "tube", 15, 15000, 30, "BTH-202610-069", "2028-05-31"},
		{"Hepatitis B Vaksin (HB-0)", "Obat Neonatus", "vial", 15, 45000, 30, "BTH-202610-070", "2027-12-31"},
		{"Vaksin BCG", "Obat Neonatus", "vial", 10, 50000, 20, "BTH-202610-071", "2027-12-31"},
		{"Vaksin Polio Oral (OPV)", "Obat Neonatus", "vial", 10, 35000, 25, "BTH-202610-072", "2027-12-31"},
		{"Minyak Telon 60 ml", "Obat Neonatus", "botol", 15, 22000, 30, "BTH-202610-073", "2028-10-31"},

		// === ALAT HABIS PAKAI (BHP) ===
		{"Sarung Tangan Steril (Ukuran 7)", "Alat Habis Pakai", "pasang", 50, 7500, 100, "BTH-202610-074", "2028-12-31"},
		{"Sarung Tangan Steril (Ukuran 7.5)", "Alat Habis Pakai", "pasang", 50, 7500, 100, "BTH-202610-075", "2028-12-31"},
		{"Sarung Tangan Non-Steril", "Alat Habis Pakai", "box", 20, 45000, 30, "BTH-202610-076", "2028-12-31"},
		{"Spuit 1 cc", "Alat Habis Pakai", "pcs", 30, 2000, 80, "BTH-202610-077", "2028-12-31"},
		{"Spuit 3 cc", "Alat Habis Pakai", "pcs", 50, 2500, 150, "BTH-202610-078", "2028-12-31"},
		{"Spuit 5 cc", "Alat Habis Pakai", "pcs", 50, 3000, 100, "BTH-202610-079", "2028-12-31"},
		{"Infus Set Dewasa", "Alat Habis Pakai", "pcs", 15, 15000, 35, "BTH-202610-080", "2028-12-31"},
		{"IV Catheter No. 18", "Alat Habis Pakai", "pcs", 20, 14000, 40, "BTH-202610-081", "2028-12-31"},
		{"IV Catheter No. 20", "Alat Habis Pakai", "pcs", 20, 14000, 40, "BTH-202610-082", "2028-12-31"},
		{"Catgut Chromic 2-0", "Alat Habis Pakai", "pack", 15, 25000, 30, "BTH-202610-083", "2028-12-31"},
		{"Catgut Chromic 3-0", "Alat Habis Pakai", "pack", 15, 25000, 30, "BTH-202610-084", "2028-12-31"},
		{"Kateter Foley No. 16", "Alat Habis Pakai", "pcs", 10, 25000, 20, "BTH-202610-085", "2028-12-31"},
		{"Urine Bag", "Alat Habis Pakai", "pcs", 15, 12000, 30, "BTH-202610-086", "2028-12-31"},
		{"Underpad Disposable", "Alat Habis Pakai", "pcs", 30, 7500, 60, "BTH-202610-087", "2028-12-31"},
		{"Masker Medis 3-Ply", "Alat Habis Pakai", "box", 10, 30000, 25, "BTH-202610-088", "2028-12-31"},
	}

	for _, item := range items {
		// A. Check / Insert Master Obat
		var obatID int
		err := db.QueryRow(`SELECT id FROM obat WHERE nama_obat = ?`, item.Nama).Scan(&obatID)
		if err == sql.ErrNoRows {
			res, err := db.Exec(`
				INSERT INTO obat (nama_obat, kategori, satuan, stok_minimum, harga_jual)
				VALUES (?, ?, ?, ?, ?)
			`, item.Nama, item.Kategori, item.Satuan, item.StokMin, item.HargaJual)
			if err != nil {
				return fmt.Errorf("failed to insert obat %s: %w", item.Nama, err)
			}
			id64, _ := res.LastInsertId()
			obatID = int(id64)
		} else if err == nil {
			// Update properties to keep current
			_, _ = db.Exec(`
				UPDATE obat
				SET kategori = ?, satuan = ?, stok_minimum = ?, harga_jual = ?
				WHERE id = ?
			`, item.Kategori, item.Satuan, item.StokMin, item.HargaJual, obatID)
		} else {
			return fmt.Errorf("failed querying obat %s: %w", item.Nama, err)
		}

		// B. Check / Insert Inventori
		var invID int
		var existingStok int
		err = db.QueryRow(`SELECT id, jumlah_stok FROM inventori WHERE obat_id = ?`, obatID).Scan(&invID, &existingStok)
		if err == sql.ErrNoRows {
			resInv, err := db.Exec(`
				INSERT INTO inventori (obat_id, jumlah_stok, tanggal_kadaluarsa, batch_number, status_stok)
				VALUES (?, ?, ?, ?, 'aman')
			`, obatID, item.StokAwal, item.Kadaluarsa, item.Batch)
			if err != nil {
				return fmt.Errorf("failed to insert inventory for obat %s: %w", item.Nama, err)
			}
			newInvID, _ := resInv.LastInsertId()

			// Record Initial Stock Transaction
			_, _ = db.Exec(`
				INSERT INTO riwayat_stok (inventori_id, bidan_id, jenis_transaksi, jumlah, keterangan, created_at)
				VALUES (?, ?, 'masuk', ?, ?, NOW())
			`, newInvID, bidanID, item.StokAwal, fmt.Sprintf("Stok awal seeder - %s (%s)", item.Nama, item.Batch))
		} else if err == nil {
			// If stock was 0 or fresh requested, refresh stock safely
			if forceFresh || existingStok == 0 {
				_, _ = db.Exec(`
					UPDATE inventori
					SET jumlah_stok = ?, tanggal_kadaluarsa = ?, batch_number = ?, status_stok = 'aman'
					WHERE id = ?
				`, item.StokAwal, item.Kadaluarsa, item.Batch, invID)
			}
		}
	}

	log.Printf(" Master obat & stok inventori klinik berhasil disemai (%d item terverifikasi)", len(items))
	return nil
}

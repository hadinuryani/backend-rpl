-- ==============================================================================
-- IC+ Klinik Bidan — SQL Fallback Seeder
-- ==============================================================================
-- PENTING: Disarankan menggunakan Go Seeder resmi yang jauh lebih aman & fleksibel:
--   go run cmd/seed/main.go
--
-- File SQL ini telah diperbaiki agar:
-- 1. TIDAK merusak / menghapus relasi rekam medis dan resep pasien (TIDAK ADA DELETE).
-- 2. Menggunakan data stok dan kadaluarsa deterministik (TIDAK ADA RAND()).
-- 3. Mengaitkan riwayat stok ke profil Bidan yang benar-benar ada di database.
-- ==============================================================================

-- 1. Insert Master Obat (Hanya memasukkan jika belum ada)
INSERT INTO obat (nama_obat, kategori, satuan, stok_minimum, harga_jual)
SELECT tmp.* FROM (
    -- VITAMIN & SUPLEMEN KEHAMILAN
    SELECT 'Asam Folat 400 mcg' AS nama_obat, 'Vitamin & Suplemen' AS kategori, 'tablet' AS satuan, 50 AS stok_minimum, 1500.00 AS harga_jual UNION ALL
    SELECT 'Asam Folat 1 mg', 'Vitamin & Suplemen', 'tablet', 50, 2000.00 UNION ALL
    SELECT 'Tablet Tambah Darah (Fe) 60 mg', 'Vitamin & Suplemen', 'tablet', 100, 1000.00 UNION ALL
    SELECT 'Ferrous Sulfate 300 mg', 'Vitamin & Suplemen', 'tablet', 50, 1500.00 UNION ALL
    SELECT 'Kalsium Laktat 500 mg', 'Vitamin & Suplemen', 'tablet', 50, 1500.00 UNION ALL
    SELECT 'Calcium Carbonate 500 mg', 'Vitamin & Suplemen', 'tablet', 50, 2000.00 UNION ALL
    SELECT 'Vitamin B6 (Pyridoxine) 10 mg', 'Vitamin & Suplemen', 'tablet', 30, 1000.00 UNION ALL
    SELECT 'Vitamin B12 50 mcg', 'Vitamin & Suplemen', 'tablet', 30, 1000.00 UNION ALL
    SELECT 'Vitamin C 500 mg', 'Vitamin & Suplemen', 'tablet', 30, 2500.00 UNION ALL
    SELECT 'Vitamin D3 1000 IU', 'Vitamin & Suplemen', 'tablet', 30, 3500.00 UNION ALL
    SELECT 'Vitamin K1 Injeksi 1 mg/0.5ml', 'Vitamin & Suplemen', 'ampul', 30, 18000.00 UNION ALL
    SELECT 'Multivitamin Ibu Hamil (Obimin AF)', 'Vitamin & Suplemen', 'kaplet', 50, 4500.00 UNION ALL
    SELECT 'DHA Omega-3 Fish Oil 500 mg', 'Vitamin & Suplemen', 'softgel', 30, 5000.00 UNION ALL
    SELECT 'Zinc 20 mg', 'Vitamin & Suplemen', 'tablet', 30, 2000.00 UNION ALL

    -- OBAT ANTI MUAL & MUNTAH (ANTIEMETIK)
    SELECT 'Ondansetron 4 mg', 'Antiemetik', 'tablet', 20, 5000.00 UNION ALL
    SELECT 'Domperidone 10 mg', 'Antiemetik', 'tablet', 20, 2500.00 UNION ALL
    SELECT 'Metoclopramide 10 mg', 'Antiemetik', 'tablet', 20, 1500.00 UNION ALL
    SELECT 'Dimenhidrinat 50 mg', 'Antiemetik', 'tablet', 20, 1500.00 UNION ALL

    -- OBAT ANALGESIK & ANTIPIRETIK
    SELECT 'Paracetamol 500 mg', 'Analgesik & Antipiretik', 'tablet', 100, 1000.00 UNION ALL
    SELECT 'Paracetamol Sirup 120 mg/5ml', 'Analgesik & Antipiretik', 'botol', 20, 12000.00 UNION ALL
    SELECT 'Ibuprofen 400 mg', 'Analgesik & Antipiretik', 'tablet', 30, 2000.00 UNION ALL
    SELECT 'Asam Mefenamat 500 mg', 'Analgesik & Antipiretik', 'kaplet', 30, 2500.00 UNION ALL

    -- OBAT ANTIHIPERTENSI & PRE-EKLAMPSIA
    SELECT 'Nifedipine 10 mg', 'Antihipertensi', 'tablet', 20, 2500.00 UNION ALL
    SELECT 'Methyldopa 250 mg', 'Antihipertensi', 'tablet', 30, 4500.00 UNION ALL
    SELECT 'MgSO4 (Magnesium Sulfat) 20% Injeksi', 'Antihipertensi', 'vial', 20, 25000.00 UNION ALL
    SELECT 'MgSO4 (Magnesium Sulfat) 40% Injeksi', 'Antihipertensi', 'vial', 15, 30000.00 UNION ALL

    -- OBAT UTEROTONIKA
    SELECT 'Oksitosin Injeksi 10 IU/ml', 'Uterotonika', 'ampul', 30, 25000.00 UNION ALL
    SELECT 'Misoprostol 200 mcg', 'Uterotonika', 'tablet', 20, 15000.00 UNION ALL
    SELECT 'Methylergometrine 0.2 mg Tablet', 'Uterotonika', 'tablet', 20, 3500.00 UNION ALL
    SELECT 'Methylergometrine 0.2 mg Injeksi', 'Uterotonika', 'ampul', 20, 22000.00 UNION ALL

    -- ANTIBIOTIK
    SELECT 'Amoxicillin 500 mg', 'Antibiotik', 'kapsul', 50, 2000.00 UNION ALL
    SELECT 'Amoxicillin Sirup 125 mg/5ml', 'Antibiotik', 'botol', 15, 14000.00 UNION ALL
    SELECT 'Ampicillin Injeksi 1 g', 'Antibiotik', 'vial', 15, 28000.00 UNION ALL
    SELECT 'Cefadroxil 500 mg', 'Antibiotik', 'kapsul', 30, 3500.00 UNION ALL
    SELECT 'Cefixime 100 mg', 'Antibiotik', 'kapsul', 20, 6000.00 UNION ALL
    SELECT 'Ceftriaxone Injeksi 1 g', 'Antibiotik', 'vial', 10, 45000.00 UNION ALL
    SELECT 'Metronidazole 500 mg', 'Antibiotik', 'tablet', 30, 2000.00 UNION ALL
    SELECT 'Eritromisin 500 mg', 'Antibiotik', 'tablet', 20, 3500.00 UNION ALL

    -- ANTIJAMUR
    SELECT 'Fluconazole 150 mg', 'Antijamur', 'kapsul', 10, 18000.00 UNION ALL
    SELECT 'Nystatin Oral Drop 100.000 IU/ml', 'Antijamur', 'botol', 10, 25000.00 UNION ALL
    SELECT 'Miconazole Krim 2%', 'Antijamur', 'tube', 10, 12000.00 UNION ALL
    SELECT 'Clotrimazole Ovula 200 mg', 'Antijamur', 'ovula', 10, 22000.00 UNION ALL

    -- SALURAN CERNA
    SELECT 'Antasida DOEN', 'Saluran Cerna', 'tablet', 30, 1000.00 UNION ALL
    SELECT 'Antasida Sirup', 'Saluran Cerna', 'botol', 15, 12000.00 UNION ALL
    SELECT 'Ranitidine 150 mg', 'Saluran Cerna', 'tablet', 20, 2000.00 UNION ALL
    SELECT 'Omeprazole 20 mg', 'Saluran Cerna', 'kapsul', 20, 3000.00 UNION ALL
    SELECT 'Oralit (ORS)', 'Saluran Cerna', 'sachet', 50, 1500.00 UNION ALL

    -- ANTIHISTAMIN & BATUK
    SELECT 'Cetirizine 10 mg', 'Antihistamin', 'tablet', 20, 2000.00 UNION ALL
    SELECT 'Chlorpheniramine Maleate (CTM) 4 mg', 'Antihistamin', 'tablet', 30, 1000.00 UNION ALL
    SELECT 'Dexamethasone 0.5 mg', 'Antihistamin', 'tablet', 20, 1500.00 UNION ALL
    SELECT 'Ambroxol 30 mg', 'Batuk & Saluran Napas', 'tablet', 30, 1500.00 UNION ALL
    SELECT 'Ambroxol Sirup 15 mg/5ml', 'Batuk & Saluran Napas', 'botol', 15, 12000.00 UNION ALL

    -- ANTISEPTIK & TOPIKAL
    SELECT 'Povidone Iodine 10% (Betadine) 60 ml', 'Antiseptik & Topikal', 'botol', 15, 15000.00 UNION ALL
    SELECT 'Alkohol 70% 300 ml', 'Antiseptik & Topikal', 'botol', 20, 16000.00 UNION ALL
    SELECT 'Gentamicin Salep 0.1%', 'Antiseptik & Topikal', 'tube', 15, 12000.00 UNION ALL
    SELECT 'Bioplacenton Gel', 'Antiseptik & Topikal', 'tube', 10, 28000.00 UNION ALL
    SELECT 'Kasa Steril 16x16 cm', 'Antiseptik & Topikal', 'pack', 30, 8000.00 UNION ALL

    -- CAIRAN INFUS & ANESTESI
    SELECT 'Ringer Laktat (RL) Infus 500 ml', 'Cairan Infus', 'botol', 20, 18000.00 UNION ALL
    SELECT 'NaCl 0.9% Infus 500 ml', 'Cairan Infus', 'botol', 20, 18000.00 UNION ALL
    SELECT 'Dextrose 5% Infus 500 ml', 'Cairan Infus', 'botol', 15, 18000.00 UNION ALL
    SELECT 'Lidocaine HCl 2% Injeksi', 'Anestesi Lokal', 'ampul', 20, 15000.00 UNION ALL
    SELECT 'Lidocaine + Epinefrin Injeksi', 'Anestesi Lokal', 'ampul', 15, 18000.00 UNION ALL

    -- KONTRASEPSI
    SELECT 'Pil KB Kombinasi (Levonorgestrel + EE)', 'Kontrasepsi', 'strip', 30, 15000.00 UNION ALL
    SELECT 'Pil KB Progestin Only (Minipil)', 'Kontrasepsi', 'strip', 20, 18000.00 UNION ALL
    SELECT 'Suntik KB 1 Bulan (Cyclofem)', 'Kontrasepsi', 'vial', 30, 25000.00 UNION ALL
    SELECT 'Suntik KB 3 Bulan (Depo Provera)', 'Kontrasepsi', 'vial', 30, 20000.00 UNION ALL
    SELECT 'IUD Copper T (AKDR)', 'Kontrasepsi', 'pcs', 10, 120000.00 UNION ALL
    SELECT 'Implant KB (Implanon/Nexplanon)', 'Kontrasepsi', 'set', 10, 220000.00 UNION ALL

    -- OBAT & VAKSIN NEONATUS
    SELECT 'Salep Mata Chloramphenicol 1%', 'Obat Neonatus', 'tube', 15, 15000.00 UNION ALL
    SELECT 'Hepatitis B Vaksin (HB-0)', 'Obat Neonatus', 'vial', 15, 45000.00 UNION ALL
    SELECT 'Vaksin BCG', 'Obat Neonatus', 'vial', 10, 50000.00 UNION ALL
    SELECT 'Vaksin Polio Oral (OPV)', 'Obat Neonatus', 'vial', 10, 35000.00 UNION ALL
    SELECT 'Minyak Telon 60 ml', 'Obat Neonatus', 'botol', 15, 22000.00 UNION ALL

    -- ALAT HABIS PAKAI (BHP)
    SELECT 'Sarung Tangan Steril (Ukuran 7)', 'Alat Habis Pakai', 'pasang', 50, 7500.00 UNION ALL
    SELECT 'Sarung Tangan Steril (Ukuran 7.5)', 'Alat Habis Pakai', 'pasang', 50, 7500.00 UNION ALL
    SELECT 'Sarung Tangan Non-Steril', 'Alat Habis Pakai', 'box', 20, 45000.00 UNION ALL
    SELECT 'Spuit 1 cc', 'Alat Habis Pakai', 'pcs', 30, 2000.00 UNION ALL
    SELECT 'Spuit 3 cc', 'Alat Habis Pakai', 'pcs', 50, 2500.00 UNION ALL
    SELECT 'Spuit 5 cc', 'Alat Habis Pakai', 'pcs', 50, 3000.00 UNION ALL
    SELECT 'Infus Set Dewasa', 'Alat Habis Pakai', 'pcs', 15, 15000.00 UNION ALL
    SELECT 'IV Catheter No. 18', 'Alat Habis Pakai', 'pcs', 20, 14000.00 UNION ALL
    SELECT 'IV Catheter No. 20', 'Alat Habis Pakai', 'pcs', 20, 14000.00 UNION ALL
    SELECT 'Catgut Chromic 2-0', 'Alat Habis Pakai', 'pack', 15, 25000.00 UNION ALL
    SELECT 'Catgut Chromic 3-0', 'Alat Habis Pakai', 'pack', 15, 25000.00 UNION ALL
    SELECT 'Kateter Foley No. 16', 'Alat Habis Pakai', 'pcs', 10, 25000.00 UNION ALL
    SELECT 'Urine Bag', 'Alat Habis Pakai', 'pcs', 15, 12000.00 UNION ALL
    SELECT 'Underpad Disposable', 'Alat Habis Pakai', 'pcs', 30, 7500.00 UNION ALL
    SELECT 'Masker Medis 3-Ply', 'Alat Habis Pakai', 'box', 10, 30000.00
) AS tmp
WHERE NOT EXISTS (
    SELECT 1 FROM obat WHERE obat.nama_obat = tmp.nama_obat
);

-- 2. Insert Inventori untuk obat yang belum memiliki baris di inventori
INSERT INTO inventori (obat_id, jumlah_stok, tanggal_kadaluarsa, batch_number, status_stok)
SELECT 
    o.id AS obat_id,
    CASE 
        WHEN o.kategori = 'Vitamin & Suplemen' THEN 120
        WHEN o.kategori = 'Antibiotik' THEN 80
        WHEN o.kategori = 'Alat Habis Pakai' THEN 100
        WHEN o.kategori = 'Cairan Infus' THEN 40
        WHEN o.kategori = 'Kontrasepsi' THEN 50
        WHEN o.kategori = 'Obat Neonatus' THEN 30
        ELSE 50
    END AS jumlah_stok,
    '2028-06-30' AS tanggal_kadaluarsa,
    CONCAT('BTH-202610-', LPAD(o.id, 4, '0')) AS batch_number,
    'aman' AS status_stok
FROM obat o
LEFT JOIN inventori i ON o.id = i.obat_id
WHERE i.id IS NULL;

-- 3. Update status stok inventori secara akurat
UPDATE inventori i
JOIN obat o ON i.obat_id = o.id
SET i.status_stok = 
  CASE
    WHEN i.jumlah_stok = 0 THEN 'habis'
    WHEN i.jumlah_stok <= o.stok_minimum THEN 'hampir_habis'
    WHEN i.tanggal_kadaluarsa <= DATE_ADD(CURDATE(), INTERVAL 3 MONTH) THEN 'hampir_kadaluarsa'
    WHEN i.tanggal_kadaluarsa <= CURDATE() THEN 'kadaluarsa'
    ELSE 'aman'
  END;

-- 4. Insert riwayat stok awal hanya untuk inventori yang belum memiliki riwayat stok
INSERT INTO riwayat_stok (inventori_id, bidan_id, jenis_transaksi, jumlah, keterangan, created_at)
SELECT 
    i.id,
    COALESCE((SELECT id FROM bidan ORDER BY id ASC LIMIT 1), 1) AS bidan_id,
    'masuk',
    i.jumlah_stok,
    CONCAT('Stok awal seeder - ', o.nama_obat, ' (Batch: ', i.batch_number, ')'),
    NOW()
FROM inventori i
JOIN obat o ON i.obat_id = o.id
LEFT JOIN riwayat_stok rs ON i.id = rs.inventori_id
WHERE rs.id IS NULL;

SELECT 'Seeding SQL Selesai Aman (Idempotent)' AS status,
       (SELECT COUNT(*) FROM obat) AS total_obat,
       (SELECT COUNT(*) FROM inventori) AS total_inventori,
       (SELECT COUNT(*) FROM riwayat_stok) AS total_riwayat_stok;

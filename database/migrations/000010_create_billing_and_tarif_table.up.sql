-- Add harga_jual to obat if it doesn't already have it
ALTER TABLE obat ADD COLUMN harga_jual DECIMAL(12,2) NOT NULL DEFAULT 0;

-- Master data tarif layanan klinik
CREATE TABLE IF NOT EXISTS tarif_layanan (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nama_layanan VARCHAR(255) NOT NULL,
    kategori VARCHAR(50) NOT NULL CHECK (kategori IN ('anc', 'kb', 'imunisasi', 'persalinan', 'umum', 'tindakan')),
    biaya DECIMAL(12, 2) NOT NULL DEFAULT 0,
    deskripsi TEXT,
    is_aktif TINYINT(1) DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE INDEX idx_tarif_kategori ON tarif_layanan(kategori);

-- Seed default clinical services
INSERT INTO tarif_layanan (nama_layanan, kategori, biaya, deskripsi) VALUES
('Pemeriksaan Kehamilan (ANC Terpadu)', 'anc', 50000, 'Pemeriksaan tensi, berat badan, TFU, DJJ, dan konsultasi kehamilan'),
('Pemeriksaan USG Kebidanan 2D', 'anc', 120000, 'Pemeriksaan USG dasar pemantauan janin dan kantung kehamilan'),
('Suntik KB 1 Bulan', 'kb', 35000, 'Pelayanan KB suntik kombinasi hormonal 1 bulan'),
('Suntik KB 3 Bulan', 'kb', 30000, 'Pelayanan KB suntik progestin 3 bulan aman untuk ibu menyusui'),
('Pemasangan / Pelepasan IUD', 'kb', 150000, 'Tindakan pemasangan atau pelepasan alat kontrasepsi dalam rahim'),
('Imunisasi Dasar Bayi & Balita', 'imunisasi', 40000, 'Layanan vaksinasi dasar sesuai buku KIA'),
('Pemeriksaan Umum & Konsultasi', 'umum', 35000, 'Pemeriksaan keluhan kesehatan umum dan diagnosa awal'),
('Perawatan Luka / Tindakan Kebidanan', 'tindakan', 50000, 'Tindakan medis minor, ganti perban, atau perawatan nifas'),
('Persalinan Normal Bidan (Pervaginam)', 'persalinan', 1500000, 'Paket pertolongan persalinan normal termasuk observasi nifas');

-- Tagihan / Invoices
CREATE TABLE IF NOT EXISTS tagihan (
    id INT AUTO_INCREMENT PRIMARY KEY,
    no_invoice VARCHAR(50) UNIQUE NOT NULL,
    antrian_id INT NULL,
    pasien_id INT NOT NULL,
    rekam_medis_id INT NULL,
    total_layanan DECIMAL(12, 2) NOT NULL DEFAULT 0,
    total_obat DECIMAL(12, 2) NOT NULL DEFAULT 0,
    total_tagihan DECIMAL(12, 2) NOT NULL DEFAULT 0,
    jumlah_bayar DECIMAL(12, 2) NOT NULL DEFAULT 0,
    kembalian DECIMAL(12, 2) NOT NULL DEFAULT 0,
    metode_pembayaran VARCHAR(30) DEFAULT 'tunai' CHECK (metode_pembayaran IN ('tunai', 'qris', 'transfer')),
    status_pembayaran VARCHAR(20) DEFAULT 'belum_lunas' CHECK (status_pembayaran IN ('belum_lunas', 'lunas', 'batal')),
    dibayar_pada DATETIME NULL,
    catatan TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (pasien_id) REFERENCES pasien(id),
    FOREIGN KEY (antrian_id) REFERENCES antrian(id),
    FOREIGN KEY (rekam_medis_id) REFERENCES rekam_medis(id)
);

CREATE INDEX idx_tagihan_pasien ON tagihan(pasien_id);
CREATE INDEX idx_tagihan_status ON tagihan(status_pembayaran);
CREATE INDEX idx_tagihan_created ON tagihan(created_at);

-- Detail item tagihan (Line items)
CREATE TABLE IF NOT EXISTS tagihan_item (
    id INT AUTO_INCREMENT PRIMARY KEY,
    tagihan_id INT NOT NULL,
    jenis_item VARCHAR(20) NOT NULL CHECK (jenis_item IN ('layanan', 'obat')),
    item_id INT NULL,
    nama_item VARCHAR(255) NOT NULL,
    jumlah INT NOT NULL DEFAULT 1,
    harga_satuan DECIMAL(12, 2) NOT NULL DEFAULT 0,
    subtotal DECIMAL(12, 2) NOT NULL DEFAULT 0,
    FOREIGN KEY (tagihan_id) REFERENCES tagihan(id) ON DELETE CASCADE
);

CREATE INDEX idx_tagihan_item_tagihan ON tagihan_item(tagihan_id);

-- Migration UP: 000014_sync_frontend_v2
-- Aligns backend database schema with all active frontend workflows

-- 1. Expand clinic status options to support emergency & break modes
ALTER TABLE klinik_status DROP CHECK klinik_status_chk_1;
ALTER TABLE klinik_status ADD CONSTRAINT klinik_status_chk_1 CHECK (status IN ('buka', 'darurat', 'istirahat', 'tutup', 'libur'));

-- 2. Expand queue (antrian) with 'proses' status and registration/visit metadata
ALTER TABLE antrian DROP CHECK antrian_chk_1;
ALTER TABLE antrian ADD CONSTRAINT antrian_chk_1 CHECK (status IN ('menunggu', 'proses', 'selesai', 'batal'));

ALTER TABLE antrian
  ADD COLUMN no_registrasi VARCHAR(30) NULL AFTER no_antrian,
  ADD COLUMN layanan_nama VARCHAR(255) NULL AFTER no_registrasi,
  ADD COLUMN layanan_id VARCHAR(50) NULL AFTER layanan_nama,
  ADD COLUMN jam_janji VARCHAR(60) NULL AFTER tanggal_kunjungan,
  ADD COLUMN jam_hadir VARCHAR(30) NULL AFTER jam_janji,
  ADD COLUMN status_kedatangan VARCHAR(20) DEFAULT 'belum' AFTER jam_hadir,
  ADD COLUMN catatan_pasien TEXT NULL AFTER prioritas_alasan,
  ADD COLUMN alasan_batal TEXT NULL AFTER catatan_pasien,
  ADD COLUMN dibatalkan_oleh VARCHAR(30) NULL AFTER alasan_batal,
  ADD COLUMN catatan_bidan TEXT NULL AFTER dibatalkan_oleh,
  ADD COLUMN waktu_selesai VARCHAR(30) NULL AFTER catatan_bidan;

-- 3. Expand pasien with emergency contact & spouse fields, widen golongan_darah
ALTER TABLE pasien
  MODIFY COLUMN golongan_darah VARCHAR(20) NULL,
  ADD COLUMN kontak_darurat_nama VARCHAR(255) NULL AFTER alamat,
  ADD COLUMN kontak_darurat_hp VARCHAR(30) NULL AFTER kontak_darurat_nama,
  ADD COLUMN nama_suami VARCHAR(255) NULL AFTER kontak_darurat_hp;

-- 4. Expand bidan with full professional profile & legal credentials
ALTER TABLE bidan
  ADD COLUMN nik VARCHAR(20) NULL AFTER nama_lengkap,
  ADD COLUMN sipb VARCHAR(120) NULL AFTER no_str,
  ADD COLUMN no_ibi VARCHAR(100) NULL AFTER sipb,
  ADD COLUMN faskes_code VARCHAR(60) NULL AFTER no_ibi,
  ADD COLUMN pendidikan VARCHAR(255) NULL AFTER faskes_code,
  ADD COLUMN institusi VARCHAR(255) NULL AFTER pendidikan,
  ADD COLUMN tahun_lulus VARCHAR(10) NULL AFTER institusi,
  ADD COLUMN pengalaman_tahun VARCHAR(100) NULL AFTER tahun_lulus,
  ADD COLUMN spesialisasi TEXT NULL AFTER pengalaman_tahun,
  ADD COLUMN no_telepon_darurat VARCHAR(30) NULL AFTER no_wa,
  ADD COLUMN alamat_praktik TEXT NULL AFTER no_telepon_darurat,
  ADD COLUMN kota VARCHAR(100) NULL AFTER alamat_praktik,
  ADD COLUMN jam_operasional VARCHAR(150) NULL AFTER kota,
  ADD COLUMN bio TEXT NULL AFTER jam_operasional;

-- 5. Expand obat with code, buy price, and storage temperature
ALTER TABLE obat
  ADD COLUMN kode_obat VARCHAR(30) NULL AFTER id,
  ADD COLUMN harga_beli DECIMAL(12,2) NOT NULL DEFAULT 0 AFTER stok_minimum,
  ADD COLUMN suhu_simpan VARCHAR(100) DEFAULT 'Suhu Kamar (<25C)' AFTER harga_jual;

UPDATE obat SET kode_obat = CONCAT('OBT-', LPAD(id, 3, '0')) WHERE kode_obat IS NULL;
CREATE UNIQUE INDEX idx_obat_kode ON obat(kode_obat);

-- 6. Expand rekam_medis with tindakan, saran, and rencana_kontrol
ALTER TABLE rekam_medis
  ADD COLUMN tindakan TEXT NULL AFTER keluhan_utama,
  ADD COLUMN saran TEXT NULL AFTER catatan_tambahan,
  ADD COLUMN rencana_kontrol VARCHAR(50) NULL AFTER saran;

-- 7. Expand billing (tagihan & tarif_layanan)
ALTER TABLE tagihan
  ADD COLUMN no_kwitansi VARCHAR(50) NULL AFTER no_invoice,
  ADD COLUMN layanan_nama VARCHAR(255) NULL AFTER rekam_medis_id,
  ADD COLUMN waktu_bayar VARCHAR(30) NULL AFTER dibayar_pada,
  ADD COLUMN email_terkirim TINYINT(1) DEFAULT 0 AFTER waktu_bayar;

ALTER TABLE tarif_layanan DROP CHECK tarif_layanan_chk_1;
ALTER TABLE tarif_layanan ADD COLUMN kode_tarif VARCHAR(30) NULL AFTER id;
UPDATE tarif_layanan SET kode_tarif = CONCAT('TRF-', LPAD(id, 3, '0')) WHERE kode_tarif IS NULL;
CREATE UNIQUE INDEX idx_tarif_kode ON tarif_layanan(kode_tarif);

-- 8. Cashier expenses table (pengeluaran_kas)
CREATE TABLE IF NOT EXISTS pengeluaran_kas (
    id INT AUTO_INCREMENT PRIMARY KEY,
    bidan_id INT NULL,
    kode_pengeluaran VARCHAR(40) UNIQUE NOT NULL,
    tanggal DATE NOT NULL,
    waktu VARCHAR(20) NULL,
    no_bukti VARCHAR(100) NULL,
    kategori VARCHAR(100) NOT NULL,
    kategori_key VARCHAR(50) NOT NULL DEFAULT 'operasional',
    deskripsi TEXT NOT NULL,
    penerima VARCHAR(255) NOT NULL,
    nominal DECIMAL(12,2) NOT NULL DEFAULT 0,
    metode_bayar VARCHAR(50) NOT NULL DEFAULT 'Tunai Kas',
    petugas VARCHAR(150) NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'Lunas',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (bidan_id) REFERENCES bidan(id) ON DELETE SET NULL
);

CREATE INDEX idx_pengeluaran_tanggal ON pengeluaran_kas(tanggal);

-- 9. Weekly practice schedule & holiday calendar tables
CREATE TABLE IF NOT EXISTS jadwal_praktik (
    id INT AUTO_INCREMENT PRIMARY KEY,
    hari VARCHAR(20) UNIQUE NOT NULL,
    day_order INT NOT NULL DEFAULT 1,
    is_open TINYINT(1) NOT NULL DEFAULT 1,
    jam_buka VARCHAR(10) NOT NULL DEFAULT '08:00',
    jam_tutup VARCHAR(10) NOT NULL DEFAULT '17:00',
    ada_istirahat TINYINT(1) NOT NULL DEFAULT 1,
    jam_istirahat_mulai VARCHAR(10) NOT NULL DEFAULT '12:00',
    jam_istirahat_selesai VARCHAR(10) NOT NULL DEFAULT '13:00',
    kuota INT NOT NULL DEFAULT 25,
    estimasi_menit INT NOT NULL DEFAULT 15,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

INSERT INTO jadwal_praktik (hari, day_order, is_open, jam_buka, jam_tutup, ada_istirahat, jam_istirahat_mulai, jam_istirahat_selesai, kuota, estimasi_menit) VALUES
('Senin', 1, 1, '08:00', '17:00', 1, '12:00', '13:00', 25, 15),
('Selasa', 2, 1, '08:00', '17:00', 1, '12:00', '13:00', 25, 15),
('Rabu', 3, 1, '08:00', '17:00', 1, '12:00', '13:00', 25, 15),
('Kamis', 4, 1, '08:00', '17:00', 1, '12:00', '13:00', 25, 15),
('Jumat', 5, 1, '08:00', '17:00', 1, '11:30', '13:00', 20, 15),
('Sabtu', 6, 1, '08:00', '14:00', 0, '12:00', '13:00', 15, 20),
('Minggu', 7, 0, '08:00', '12:00', 0, '12:00', '13:00', 0, 15)
ON DUPLICATE KEY UPDATE day_order = VALUES(day_order);

CREATE TABLE IF NOT EXISTS hari_libur (
    id INT AUTO_INCREMENT PRIMARY KEY,
    tanggal DATE UNIQUE NOT NULL,
    keterangan VARCHAR(255) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 10. Widen pengaturan.nilai to TEXT to store JSON clinic settings, About, & FAQs
ALTER TABLE pengaturan MODIFY COLUMN nilai TEXT NOT NULL;

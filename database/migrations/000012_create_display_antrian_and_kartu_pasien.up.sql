-- Alter pasien table with No. RM, NIK, and Kategori Pasien (BPJS/Umum)
ALTER TABLE pasien
  ADD COLUMN no_rm VARCHAR(30) UNIQUE NULL AFTER user_id,
  ADD COLUMN nik VARCHAR(20) NULL AFTER nama_lengkap,
  ADD COLUMN kategori_pasien VARCHAR(20) DEFAULT 'umum' AFTER jenis_kelamin;

-- Backfill existing patients with generated No. RM (e.g. RM-00001)
UPDATE pasien SET no_rm = CONCAT('RM-', LPAD(id, 5, '0')) WHERE no_rm IS NULL OR no_rm = '';

-- Alter antrian table to track calling state for TV display & audio caller
ALTER TABLE antrian
  ADD COLUMN is_called TINYINT(1) DEFAULT 0 AFTER status,
  ADD COLUMN waktu_panggil DATETIME NULL AFTER is_called,
  ADD COLUMN panggilan_ke INT DEFAULT 0 AFTER waktu_panggil,
  ADD COLUMN ruang_panggil VARCHAR(50) DEFAULT 'Ruang Periksa Bidan' AFTER panggilan_ke;

CREATE INDEX idx_antrian_is_called ON antrian(is_called);
CREATE INDEX idx_pasien_nik ON pasien(nik);

-- Queue display settings
INSERT INTO pengaturan (kunci, nilai) VALUES
('running_text_antrian', 'Selamat Datang di Praktik Mandiri Bidan & Klinik Indah Care Plus. Mengutamakan Pelayanan Kebidanan Ramah, Nyaman, dan Berstandar Kemenkes RI.'),
('suara_loket_nama', 'Ruang Periksa Bidan'),
('suara_aktif', 'true')
ON DUPLICATE KEY UPDATE nilai = VALUES(nilai);

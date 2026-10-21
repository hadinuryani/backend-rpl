-- Alter rekam_medis with specific midwife clinical fields (ANC, KB, Imunisasi)
ALTER TABLE rekam_medis
  ADD COLUMN kategori_kunjungan VARCHAR(50) DEFAULT 'umum' AFTER antrian_id,
  ADD COLUMN hpht DATE NULL AFTER keluhan_utama,
  ADD COLUMN hpl DATE NULL AFTER hpht,
  ADD COLUMN usia_kehamilan VARCHAR(50) NULL AFTER hpl,
  ADD COLUMN gpa VARCHAR(30) NULL AFTER usia_kehamilan,
  ADD COLUMN djj INT NULL AFTER kondisi_janin,
  ADD COLUMN lila DECIMAL(5,2) NULL AFTER djj,
  ADD COLUMN posisi_janin VARCHAR(50) NULL AFTER lila,
  ADD COLUMN metode_kb VARCHAR(50) NULL AFTER posisi_janin,
  ADD COLUMN tanggal_kembali_kb DATE NULL AFTER metode_kb,
  ADD COLUMN nama_anak VARCHAR(150) NULL AFTER tanggal_kembali_kb,
  ADD COLUMN tanggal_lahir_anak DATE NULL AFTER nama_anak,
  ADD COLUMN jenis_vaksin VARCHAR(100) NULL AFTER tanggal_lahir_anak,
  ADD COLUMN tinggi_badan DECIMAL(5,2) NULL AFTER berat_badan,
  ADD COLUMN lingkar_kepala DECIMAL(5,2) NULL AFTER tinggi_badan,
  ADD COLUMN suhu_tubuh DECIMAL(4,1) NULL AFTER lingkar_kepala;

CREATE INDEX idx_rekam_medis_kategori ON rekam_medis(kategori_kunjungan);

-- Create surat_medis table for official clinic letters
CREATE TABLE IF NOT EXISTS surat_medis (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nomor_surat VARCHAR(100) UNIQUE NOT NULL,
    jenis_surat VARCHAR(50) NOT NULL,
    pasien_id INT NOT NULL,
    bidan_id INT NOT NULL,
    rekam_medis_id INT NULL,
    tanggal_surat DATE NOT NULL,
    keperluan VARCHAR(255) NULL,
    isi_surat JSON NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (pasien_id) REFERENCES pasien(id),
    FOREIGN KEY (bidan_id) REFERENCES bidan(id),
    FOREIGN KEY (rekam_medis_id) REFERENCES rekam_medis(id) ON DELETE SET NULL
);

CREATE INDEX idx_surat_medis_pasien ON surat_medis(pasien_id);
CREATE INDEX idx_surat_medis_jenis ON surat_medis(jenis_surat);
CREATE INDEX idx_surat_medis_tanggal ON surat_medis(tanggal_surat);

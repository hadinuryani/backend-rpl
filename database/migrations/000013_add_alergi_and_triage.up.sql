-- Migration UP: 000013_add_alergi_and_triage
ALTER TABLE pasien
  ADD COLUMN riwayat_alergi VARCHAR(255) DEFAULT 'Tidak ada' AFTER golongan_darah;

ALTER TABLE antrian
  ADD COLUMN is_cito TINYINT(1) DEFAULT 0 AFTER status,
  ADD COLUMN prioritas_alasan VARCHAR(255) NULL AFTER is_cito;

CREATE INDEX idx_antrian_is_cito ON antrian(is_cito);

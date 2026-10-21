-- Migration DOWN: 000013_add_alergi_and_triage
ALTER TABLE antrian DROP COLUMN prioritas_alasan;
ALTER TABLE antrian DROP COLUMN is_cito;
ALTER TABLE pasien DROP COLUMN riwayat_alergi;

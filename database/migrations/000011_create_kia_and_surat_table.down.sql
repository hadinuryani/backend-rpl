DROP TABLE IF EXISTS surat_medis;

ALTER TABLE rekam_medis
  DROP COLUMN IF EXISTS kategori_kunjungan,
  DROP COLUMN IF EXISTS hpht,
  DROP COLUMN IF EXISTS hpl,
  DROP COLUMN IF EXISTS usia_kehamilan,
  DROP COLUMN IF EXISTS gpa,
  DROP COLUMN IF EXISTS djj,
  DROP COLUMN IF EXISTS lila,
  DROP COLUMN IF EXISTS posisi_janin,
  DROP COLUMN IF EXISTS metode_kb,
  DROP COLUMN IF EXISTS tanggal_kembali_kb,
  DROP COLUMN IF EXISTS nama_anak,
  DROP COLUMN IF EXISTS tanggal_lahir_anak,
  DROP COLUMN IF EXISTS jenis_vaksin,
  DROP COLUMN IF EXISTS tinggi_badan,
  DROP COLUMN IF EXISTS lingkar_kepala,
  DROP COLUMN IF EXISTS suhu_tubuh;

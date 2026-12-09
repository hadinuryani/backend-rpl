-- Migration DOWN: 000014_sync_frontend_v2

DROP TABLE IF EXISTS hari_libur;
DROP TABLE IF EXISTS jadwal_praktik;
DROP TABLE IF EXISTS pengeluaran_kas;

ALTER TABLE tarif_layanan DROP INDEX idx_tarif_kode;
ALTER TABLE tarif_layanan DROP COLUMN kode_tarif;

ALTER TABLE tagihan
  DROP COLUMN email_terkirim,
  DROP COLUMN waktu_bayar,
  DROP COLUMN layanan_nama,
  DROP COLUMN no_kwitansi;

ALTER TABLE rekam_medis
  DROP COLUMN rencana_kontrol,
  DROP COLUMN saran,
  DROP COLUMN tindakan;

ALTER TABLE obat DROP INDEX idx_obat_kode;
ALTER TABLE obat
  DROP COLUMN suhu_simpan,
  DROP COLUMN harga_beli,
  DROP COLUMN kode_obat;

ALTER TABLE bidan
  DROP COLUMN bio,
  DROP COLUMN jam_operasional,
  DROP COLUMN kota,
  DROP COLUMN alamat_praktik,
  DROP COLUMN no_telepon_darurat,
  DROP COLUMN spesialisasi,
  DROP COLUMN pengalaman_tahun,
  DROP COLUMN tahun_lulus,
  DROP COLUMN institusi,
  DROP COLUMN pendidikan,
  DROP COLUMN faskes_code,
  DROP COLUMN no_ibi,
  DROP COLUMN sipb,
  DROP COLUMN nik;

ALTER TABLE pasien
  DROP COLUMN nama_suami,
  DROP COLUMN kontak_darurat_hp,
  DROP COLUMN kontak_darurat_nama;

ALTER TABLE antrian
  DROP COLUMN waktu_selesai,
  DROP COLUMN catatan_bidan,
  DROP COLUMN dibatalkan_oleh,
  DROP COLUMN alasan_batal,
  DROP COLUMN catatan_pasien,
  DROP COLUMN status_kedatangan,
  DROP COLUMN jam_hadir,
  DROP COLUMN jam_janji,
  DROP COLUMN layanan_id,
  DROP COLUMN layanan_nama,
  DROP COLUMN no_registrasi;

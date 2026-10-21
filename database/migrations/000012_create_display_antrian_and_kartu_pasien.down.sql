ALTER TABLE antrian
  DROP COLUMN ruang_panggil,
  DROP COLUMN panggilan_ke,
  DROP COLUMN waktu_panggil,
  DROP COLUMN is_called;

ALTER TABLE pasien
  DROP COLUMN kategori_pasien,
  DROP COLUMN nik,
  DROP COLUMN no_rm;

DELETE FROM pengaturan WHERE kunci IN ('running_text_antrian', 'suara_loket_nama', 'suara_aktif');

-- Migration DOWN: 000015_add_search_and_composite_indexes
DROP INDEX idx_pasien_nama_lengkap ON pasien;
DROP INDEX idx_pasien_created_at ON pasien;

DROP INDEX idx_antrian_tgl_status_cito_no ON antrian;
DROP INDEX idx_antrian_display ON antrian;
DROP INDEX idx_antrian_no_antrian ON antrian;

DROP INDEX idx_obat_nama ON obat;
DROP INDEX idx_riwayat_stok_created_at ON riwayat_stok;

DROP INDEX idx_rekam_medis_created_at ON rekam_medis;
DROP INDEX idx_surat_medis_created_at ON surat_medis;

DROP INDEX idx_tagihan_no_kwitansi ON tagihan;
DROP INDEX idx_tagihan_dibayar_pada ON tagihan;
DROP INDEX idx_tagihan_status_created ON tagihan;
DROP INDEX idx_tagihan_status_dibayar ON tagihan;
DROP INDEX idx_pengeluaran_kategori_key ON pengeluaran_kas;
DROP INDEX idx_pengeluaran_no_bukti ON pengeluaran_kas;
DROP INDEX idx_pengeluaran_tgl_created ON pengeluaran_kas;

DROP INDEX idx_jadwal_pasien_id ON jadwal_kontrol;
DROP INDEX idx_jadwal_tgl_status ON jadwal_kontrol;

-- Migration UP: 000015_add_search_and_composite_indexes
-- Adds indexes for frequent searches, sorting, dashboard stats, and composite lookups

-- 1. Patient search & sorting indexes
CREATE INDEX idx_pasien_nama_lengkap ON pasien(nama_lengkap);
CREATE INDEX idx_pasien_created_at ON pasien(created_at);

-- 2. Queue composite & display indexes
CREATE INDEX idx_antrian_tgl_status_cito_no ON antrian(tanggal_kunjungan, status, is_cito, no_antrian);
CREATE INDEX idx_antrian_display ON antrian(tanggal_kunjungan, is_called, status, waktu_panggil);
CREATE INDEX idx_antrian_no_antrian ON antrian(no_antrian);

-- 3. Pharmacy search & history sorting indexes
CREATE INDEX idx_obat_nama ON obat(nama_obat);
CREATE INDEX idx_riwayat_stok_created_at ON riwayat_stok(created_at);

-- 4. Medical records & letters archive sorting indexes
CREATE INDEX idx_rekam_medis_created_at ON rekam_medis(created_at);
CREATE INDEX idx_surat_medis_created_at ON surat_medis(created_at);

-- 5. Cashier, billing, and expense indexes
CREATE INDEX idx_tagihan_no_kwitansi ON tagihan(no_kwitansi);
CREATE INDEX idx_tagihan_dibayar_pada ON tagihan(dibayar_pada);
CREATE INDEX idx_tagihan_status_created ON tagihan(status_pembayaran, created_at);
CREATE INDEX idx_tagihan_status_dibayar ON tagihan(status_pembayaran, dibayar_pada);
CREATE INDEX idx_pengeluaran_kategori_key ON pengeluaran_kas(kategori_key);
CREATE INDEX idx_pengeluaran_no_bukti ON pengeluaran_kas(no_bukti);
CREATE INDEX idx_pengeluaran_tgl_created ON pengeluaran_kas(tanggal, created_at);

-- 6. Control schedule lookup & H-1 scheduler composite index
CREATE INDEX idx_jadwal_pasien_id ON jadwal_kontrol(pasien_id);
CREATE INDEX idx_jadwal_tgl_status ON jadwal_kontrol(tanggal_kontrol, status_notifikasi);

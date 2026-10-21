CREATE TABLE IF NOT EXISTS inventori (
    id INT AUTO_INCREMENT PRIMARY KEY,
    obat_id INT UNIQUE NOT NULL,
    jumlah_stok INT NOT NULL DEFAULT 0,
    tanggal_kadaluarsa DATE,
    batch_number VARCHAR(100),
    status_stok VARCHAR(30) DEFAULT 'aman'
        CHECK (status_stok IN ('aman', 'hampir_habis', 'habis', 'hampir_kadaluarsa', 'kadaluarsa')),
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (obat_id) REFERENCES obat(id)
);

CREATE INDEX idx_inventori_status_stok ON inventori(status_stok);

CREATE TABLE IF NOT EXISTS riwayat_stok (
    id INT AUTO_INCREMENT PRIMARY KEY,
    inventori_id INT NOT NULL,
    bidan_id INT NOT NULL,
    jenis_transaksi VARCHAR(10) NOT NULL CHECK (jenis_transaksi IN ('masuk', 'keluar')),
    jumlah INT NOT NULL,
    keterangan TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (inventori_id) REFERENCES inventori(id),
    FOREIGN KEY (bidan_id) REFERENCES bidan(id)
);

CREATE INDEX idx_riwayat_stok_inventori ON riwayat_stok(inventori_id);

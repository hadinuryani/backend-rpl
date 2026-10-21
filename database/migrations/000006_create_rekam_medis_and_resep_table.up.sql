CREATE TABLE IF NOT EXISTS rekam_medis (
    id INT AUTO_INCREMENT PRIMARY KEY,
    antrian_id INT UNIQUE NOT NULL,
    bidan_id INT NOT NULL,
    keluhan_utama TEXT NOT NULL,
    tekanan_darah VARCHAR(20),
    berat_badan DECIMAL(5,2),
    tinggi_fundus_uteri DECIMAL(5,2),
    kondisi_janin TEXT,
    catatan_tambahan TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (antrian_id) REFERENCES antrian(id),
    FOREIGN KEY (bidan_id) REFERENCES bidan(id)
);

CREATE INDEX idx_rekam_medis_antrian ON rekam_medis(antrian_id);

CREATE TABLE IF NOT EXISTS resep (
    id INT AUTO_INCREMENT PRIMARY KEY,
    rekam_medis_id INT UNIQUE NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (rekam_medis_id) REFERENCES rekam_medis(id)
);

CREATE TABLE IF NOT EXISTS detail_resep (
    id INT AUTO_INCREMENT PRIMARY KEY,
    resep_id INT NOT NULL,
    obat_id INT NOT NULL,
    dosis VARCHAR(100) NOT NULL,
    aturan_pakai VARCHAR(255) NOT NULL,
    catatan TEXT,
    FOREIGN KEY (resep_id) REFERENCES resep(id) ON DELETE CASCADE,
    FOREIGN KEY (obat_id) REFERENCES obat(id)
);

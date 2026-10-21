CREATE TABLE IF NOT EXISTS antrian (
    id INT AUTO_INCREMENT PRIMARY KEY,
    pasien_id INT NOT NULL,
    tanggal_kunjungan DATE NOT NULL,
    no_antrian VARCHAR(10) NOT NULL,
    keluhan TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'menunggu' CHECK (status IN ('menunggu', 'selesai', 'batal')),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (pasien_id) REFERENCES pasien(id)
);

CREATE INDEX idx_antrian_pasien_id ON antrian(pasien_id);
CREATE INDEX idx_antrian_tanggal ON antrian(tanggal_kunjungan);
CREATE INDEX idx_antrian_status ON antrian(status);

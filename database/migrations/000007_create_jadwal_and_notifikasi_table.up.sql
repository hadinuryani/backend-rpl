CREATE TABLE IF NOT EXISTS jadwal_kontrol (
    id INT AUTO_INCREMENT PRIMARY KEY,
    pasien_id INT NOT NULL,
    bidan_id INT NOT NULL,
    tanggal_kontrol DATE NOT NULL,
    catatan TEXT,
    status_notifikasi VARCHAR(20) DEFAULT 'belum' CHECK (status_notifikasi IN ('belum', 'terkirim', 'gagal')),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (pasien_id) REFERENCES pasien(id),
    FOREIGN KEY (bidan_id) REFERENCES bidan(id)
);

CREATE INDEX idx_jadwal_tanggal ON jadwal_kontrol(tanggal_kontrol);
CREATE INDEX idx_jadwal_status_notif ON jadwal_kontrol(status_notifikasi);

CREATE TABLE IF NOT EXISTS notifikasi (
    id INT AUTO_INCREMENT PRIMARY KEY,
    pasien_id INT NOT NULL,
    jadwal_kontrol_id INT NULL,
    judul VARCHAR(255) NOT NULL,
    pesan TEXT NOT NULL,
    channel VARCHAR(50) DEFAULT 'whatsapp',
    status_kirim VARCHAR(20) DEFAULT 'terkirim' CHECK (status_kirim IN ('terkirim', 'gagal', 'pending')),
    is_read TINYINT(1) DEFAULT 0,
    sent_at DATETIME NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (pasien_id) REFERENCES pasien(id),
    FOREIGN KEY (jadwal_kontrol_id) REFERENCES jadwal_kontrol(id)
);

CREATE INDEX idx_notifikasi_pasien ON notifikasi(pasien_id);

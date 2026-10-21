CREATE TABLE IF NOT EXISTS pengaturan (
    kunci VARCHAR(100) PRIMARY KEY,
    nilai VARCHAR(255) NOT NULL,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

INSERT INTO pengaturan (kunci, nilai) VALUES
('waktu_pengingat', '08:00'),
('nama_klinik', 'Klinik Indah Care Plus (IC+)'),
('alamat_klinik', 'Jl. Indah Care No. 45, Jakarta'),
('jam_kontrol', '08:00 - selesai')
ON DUPLICATE KEY UPDATE nilai = VALUES(nilai);

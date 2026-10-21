CREATE TABLE IF NOT EXISTS klinik_status (
    id INT AUTO_INCREMENT PRIMARY KEY,
    bidan_id INT NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('buka', 'tutup', 'libur')),
    catatan TEXT,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (bidan_id) REFERENCES bidan(id)
);

package models

import "time"

// JadwalPraktik represents a weekly practice schedule entry for a day.
type JadwalPraktik struct {
	ID                  int       `json:"id"`
	Hari                string    `json:"hari"`
	DayOrder            int       `json:"day_order"`
	IsOpen              bool      `json:"is_open"`
	JamBuka             string    `json:"jam_buka"`
	JamTutup            string    `json:"jam_tutup"`
	AdaIstirahat        bool      `json:"ada_istirahat"`
	JamIstirahatMulai   string    `json:"jam_istirahat_mulai"`
	JamIstirahatSelesai string    `json:"jam_istirahat_selesai"`
	Kuota               int       `json:"kuota"`
	EstimasiMenit       int       `json:"estimasi_menit"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// HariLibur represents a clinic holiday / leave date.
type HariLibur struct {
	ID         int       `json:"id"`
	Tanggal    string    `json:"tanggal"`
	Keterangan string    `json:"keterangan"`
	CreatedAt  time.Time `json:"created_at"`
}

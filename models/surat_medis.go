package models

import "time"

// SuratMedis represents the surat_medis table for official medical letters.
type SuratMedis struct {
	ID           int       `json:"id"`
	NomorSurat   string    `json:"nomor_surat"`
	JenisSurat   string    `json:"jenis_surat"` // skh, sks, rujukan, sk_lahir
	PasienID     int       `json:"pasien_id"`
	BidanID      int       `json:"bidan_id"`
	RekamMedisID *int      `json:"rekam_medis_id,omitempty"`
	TanggalSurat string    `json:"tanggal_surat"`
	Keperluan    string    `json:"keperluan"`
	IsiSurat     string    `json:"isi_surat"` // JSON string of specific fields
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// Joined fields
	NamaPasien         string  `json:"nama_pasien,omitempty"`
	TanggalLahirPasien string  `json:"tanggal_lahir_pasien,omitempty"`
	UmurPasien         int     `json:"umur_pasien,omitempty"`
	AlamatPasien       string  `json:"alamat_pasien,omitempty"`
	NoWAPasien         string  `json:"no_wa_pasien,omitempty"`
	JenisKelaminPasien string  `json:"jenis_kelamin_pasien,omitempty"`
	GolonganDarah      string  `json:"golongan_darah,omitempty"`
	NamaBidan          string  `json:"nama_bidan,omitempty"`
	NoSTRBidan         *string `json:"no_str_bidan,omitempty"`
}

// LaporanStatistik KIA & Kunjungan summary for Dinkes / Clinic reports
type LaporanKunjungan struct {
	TotalKunjungan   int            `json:"total_kunjungan"`
	TotalANC         int            `json:"total_anc"`
	TotalKB          int            `json:"total_kb"`
	TotalImunisasi   int            `json:"total_imunisasi"`
	TotalUmum        int            `json:"total_umum"`
	TotalNifas       int            `json:"total_nifas"`
	BreakdownMetodeKB map[string]int `json:"breakdown_metode_kb"`
	TopVaksin        []StatItem     `json:"top_vaksin"`
	TopLayanan       []StatItem     `json:"top_layanan"`
	TopObatKeluar    []StatItem     `json:"top_obat_keluar"`
}

type StatItem struct {
	Nama   string `json:"nama"`
	Jumlah int    `json:"jumlah"`
}

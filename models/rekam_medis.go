package models

import "time"

// RekamMedis represents the rekam_medis (medical records) table.
type RekamMedis struct {
	ID                int       `json:"id"`
	AntrianID         int       `json:"antrian_id"`
	KategoriKunjungan string    `json:"kategori_kunjungan"` // anc, kb, imunisasi, umum, nifas
	BidanID           int       `json:"bidan_id"`
	PasienID          int       `json:"pasien_id,omitempty"`
	KeluhanUtama      string    `json:"keluhan_utama"`
	Tindakan          *string   `json:"tindakan,omitempty"`
	HPHT              *string   `json:"hpht,omitempty"`
	HPL               *string   `json:"hpl,omitempty"`
	UsiaKehamilan     *string   `json:"usia_kehamilan,omitempty"`
	GPA               *string   `json:"gpa,omitempty"`
	TekananDarah      *string   `json:"tekanan_darah,omitempty"`
	BeratBadan        *float64  `json:"berat_badan,omitempty"`
	TinggiBadan       *float64  `json:"tinggi_badan,omitempty"`
	LingkarKepala     *float64  `json:"lingkar_kepala,omitempty"`
	SuhuTubuh         *float64  `json:"suhu_tubuh,omitempty"`
	TinggiFundusUteri *float64  `json:"tinggi_fundus_uteri,omitempty"`
	KondisiJanin      *string   `json:"kondisi_janin,omitempty"`
	DJJ               *int      `json:"djj,omitempty"`
	LILA              *float64  `json:"lila,omitempty"`
	PosisiJanin       *string   `json:"posisi_janin,omitempty"`
	MetodeKB          *string   `json:"metode_kb,omitempty"`
	TanggalKembaliKB  *string   `json:"tanggal_kembali_kb,omitempty"`
	NamaAnak          *string   `json:"nama_anak,omitempty"`
	TanggalLahirAnak  *string   `json:"tanggal_lahir_anak,omitempty"`
	JenisVaksin       *string   `json:"jenis_vaksin,omitempty"`
	CatatanTambahan   *string   `json:"catatan_tambahan,omitempty"`
	Saran             *string   `json:"saran,omitempty"`
	RencanaKontrol    *string   `json:"rencana_kontrol,omitempty"`
	CreatedAt         time.Time `json:"created_at"`

	// Joined fields
	NamaPasien       string `json:"nama_pasien,omitempty"`
	NoRM             string `json:"no_rm,omitempty"`
	NIK              string `json:"nik,omitempty"`
	Umur             int    `json:"umur,omitempty"`
	GolonganDarah    string `json:"golongan_darah,omitempty"`
	LayananNama      string `json:"layanan_nama,omitempty"`
	TanggalKunjungan string `json:"tanggal_kunjungan,omitempty"`
	NamaBidan        string `json:"nama_bidan,omitempty"`
}

package dto

import "ic-plus-backend/models"

// CreateRekamMedisRequest is the request body for creating a medical record + prescription.
// When resep items are provided, the antrian is auto-completed in a single transaction.
type CreateRekamMedisRequest struct {
	AntrianID         int              `json:"antrian_id" validate:"required"`
	KategoriKunjungan string           `json:"kategori_kunjungan" validate:"omitempty"` // anc, kb, imunisasi, umum, nifas
	KeluhanUtama      string           `json:"keluhan_utama" validate:"required"`
	Tindakan          string           `json:"tindakan" validate:"omitempty"`
	HPHT              string           `json:"hpht" validate:"omitempty"`
	HPL               string           `json:"hpl" validate:"omitempty"`
	UsiaKehamilan     string           `json:"usia_kehamilan" validate:"omitempty"`
	GPA               string           `json:"gpa" validate:"omitempty"`
	TekananDarah      string           `json:"tekanan_darah" validate:"omitempty"`
	BeratBadan        *float64         `json:"berat_badan" validate:"omitempty,gt=0"`
	TinggiBadan       *float64         `json:"tinggi_badan" validate:"omitempty"`
	LingkarKepala     *float64         `json:"lingkar_kepala" validate:"omitempty"`
	SuhuTubuh         *float64         `json:"suhu_tubuh" validate:"omitempty"`
	TinggiFundusUteri *float64         `json:"tinggi_fundus_uteri" validate:"omitempty"`
	KondisiJanin      string           `json:"kondisi_janin" validate:"omitempty"`
	DJJ               *int             `json:"djj" validate:"omitempty"`
	LILA              *float64         `json:"lila" validate:"omitempty"`
	PosisiJanin       string           `json:"posisi_janin" validate:"omitempty"`
	MetodeKB          string           `json:"metode_kb" validate:"omitempty"`
	TanggalKembaliKB  string           `json:"tanggal_kembali_kb" validate:"omitempty"`
	NamaAnak          string           `json:"nama_anak" validate:"omitempty"`
	TanggalLahirAnak  string           `json:"tanggal_lahir_anak" validate:"omitempty"`
	JenisVaksin       string           `json:"jenis_vaksin" validate:"omitempty"`
	CatatanTambahan   string           `json:"catatan_tambahan" validate:"omitempty"`
	Saran             string           `json:"saran" validate:"omitempty"`
	Resep             []DetailResepDTO `json:"resep" validate:"omitempty,dive"`
	LayananIDs        []int            `json:"layanan_ids" validate:"omitempty"`
	LayananNama       string           `json:"layanan_nama" validate:"omitempty"`
	PerluKontrol      bool             `json:"perlu_kontrol"`
	TanggalKontrol    string           `json:"tanggal_kontrol" validate:"omitempty"`
	CatatanKontrol    string           `json:"catatan_kontrol" validate:"omitempty"`
	IsHamil           *bool            `json:"is_hamil" validate:"omitempty"`
	BayarLangsung     bool             `json:"bayar_langsung" validate:"omitempty"`
	MetodePembayaran  string           `json:"metode_pembayaran" validate:"omitempty"`
	JumlahBayar       *float64         `json:"jumlah_bayar" validate:"omitempty"`
	CatatanPembayaran string           `json:"catatan_pembayaran" validate:"omitempty"`
	EmailTerkirim     bool             `json:"email_terkirim" validate:"omitempty"`
}

// DetailResepDTO represents a single prescription line item in the request.
type DetailResepDTO struct {
	ObatID      int    `json:"obat_id" validate:"required"`
	Jumlah      int    `json:"jumlah" validate:"required,gte=1"`
	Dosis       string `json:"dosis" validate:"required"`
	AturanPakai string `json:"aturan_pakai" validate:"required"`
	Catatan     string `json:"catatan" validate:"omitempty"`
}

// UpdateRekamMedisRequest is the request body for updating a medical record.
type UpdateRekamMedisRequest struct {
	KategoriKunjungan string   `json:"kategori_kunjungan" validate:"omitempty"`
	KeluhanUtama      string   `json:"keluhan_utama" validate:"omitempty,min=1"`
	HPHT              string   `json:"hpht" validate:"omitempty"`
	HPL               string   `json:"hpl" validate:"omitempty"`
	UsiaKehamilan     string   `json:"usia_kehamilan" validate:"omitempty"`
	GPA               string   `json:"gpa" validate:"omitempty"`
	TekananDarah      string   `json:"tekanan_darah" validate:"omitempty"`
	BeratBadan        *float64 `json:"berat_badan" validate:"omitempty,gt=0"`
	TinggiBadan       *float64 `json:"tinggi_badan" validate:"omitempty"`
	LingkarKepala     *float64 `json:"lingkar_kepala" validate:"omitempty"`
	SuhuTubuh         *float64 `json:"suhu_tubuh" validate:"omitempty"`
	TinggiFundusUteri *float64 `json:"tinggi_fundus_uteri" validate:"omitempty"`
	KondisiJanin      string   `json:"kondisi_janin" validate:"omitempty"`
	DJJ               *int     `json:"djj" validate:"omitempty"`
	LILA              *float64 `json:"lila" validate:"omitempty"`
	PosisiJanin       string   `json:"posisi_janin" validate:"omitempty"`
	MetodeKB          string   `json:"metode_kb" validate:"omitempty"`
	TanggalKembaliKB  string   `json:"tanggal_kembali_kb" validate:"omitempty"`
	NamaAnak          string   `json:"nama_anak" validate:"omitempty"`
	TanggalLahirAnak  string   `json:"tanggal_lahir_anak" validate:"omitempty"`
	JenisVaksin       string   `json:"jenis_vaksin" validate:"omitempty"`
	CatatanTambahan   string   `json:"catatan_tambahan" validate:"omitempty"`
}

// BukuKIAResponse represents the complete digital maternal & child health card
type BukuKIAResponse struct {
	PasienID           int                 `json:"pasien_id"`
	NamaPasien         string              `json:"nama_pasien"`
	TanggalLahir       string              `json:"tanggal_lahir"`
	Umur               int                 `json:"umur"`
	GolonganDarah      string              `json:"golongan_darah"`
	IsHamil            bool                `json:"is_hamil"`
	KehamilanAktif     *ANCRecordSummary   `json:"kehamilan_aktif,omitempty"`
	RiwayatANC         []models.RekamMedis `json:"riwayat_anc"`
	KBRecord           *KBRecordSummary    `json:"kb_record,omitempty"`
	RiwayatKB          []models.RekamMedis `json:"riwayat_kb"`
	ImunisasiChecklist []ImunisasiStatus   `json:"imunisasi_checklist"`
	RiwayatImunisasi   []models.RekamMedis `json:"riwayat_imunisasi"`
}

type ANCRecordSummary struct {
	HPHT           string   `json:"hpht"`
	HPL            string   `json:"hpl"`
	UsiaKehamilan  string   `json:"usia_kehamilan"`
	GPA            string   `json:"gpa"`
	TFU            *float64 `json:"tfu"`
	DJJ            *int     `json:"djj"`
	LILA           *float64 `json:"lila"`
	PosisiJanin    string   `json:"posisi_janin"`
	TekananDarah   string   `json:"tekanan_darah"`
	BeratBadan     *float64 `json:"berat_badan"`
	TanggalPeriksa string   `json:"tanggal_periksa"`
}

type KBRecordSummary struct {
	MetodeKB         string `json:"metode_kb"`
	TanggalPasang    string `json:"tanggal_pasang"`
	TanggalKembaliKB string `json:"tanggal_kembali_kb"`
	Catatan          string `json:"catatan"`
}

type ImunisasiStatus struct {
	Vaksin           string  `json:"vaksin"`
	UsiaRekomendasi  string  `json:"usia_rekomendasi"`
	SudahDiberikan   bool    `json:"sudah_diberikan"`
	TanggalDiberikan *string `json:"tanggal_diberikan,omitempty"`
	Keterangan       string  `json:"keterangan,omitempty"`
}


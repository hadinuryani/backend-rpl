package dto

import "ic-plus-backend/models"

// CreateAntrianRequest is the request body for registering a new visit.
type CreateAntrianRequest struct {
	TanggalKunjungan string `json:"tanggal_kunjungan" validate:"required"`
	Keluhan          string `json:"keluhan" validate:"required,max=500"`
	LayananNama      string `json:"layanan_nama"`
	LayananID        string `json:"layanan_id"`
	JamJanji         string `json:"jam_janji"`
	CatatanPasien    string `json:"catatan_pasien"`
	IsCito           bool   `json:"is_cito"`
	PrioritasAlasan  string `json:"prioritas_alasan"`
}

// CreateWalkInAntrianRequest is the payload for front-desk / receptionist walk-in registration.
type CreateWalkInAntrianRequest struct {
	// If existing patient:
	PasienID *int `json:"pasien_id"`

	// If new patient:
	NamaLengkap    string `json:"nama_lengkap"`
	NIK            string `json:"nik"`
	TanggalLahir   string `json:"tanggal_lahir"`
	JenisKelamin   string `json:"jenis_kelamin"`
	Alamat         string `json:"alamat"`
	NoWa           string `json:"no_wa"`
	GolonganDarah  string `json:"golongan_darah"`
	KategoriPasien string `json:"kategori_pasien"`
	RiwayatAlergi  string `json:"riwayat_alergi"`

	// Visit info:
	TanggalKunjungan string `json:"tanggal_kunjungan"`
	Keluhan          string `json:"keluhan" validate:"required,max=500"`
	LayananNama      string `json:"layanan_nama"`
	LayananID        string `json:"layanan_id"`
	JamJanji         string `json:"jam_janji"`
	IsCito           bool   `json:"is_cito"`
	PrioritasAlasan  string `json:"prioritas_alasan"`
}

// PanggilAntrianRequest is the request body for calling a patient queue number.
type PanggilAntrianRequest struct {
	RuangPanggil string `json:"ruang_panggil" validate:"omitempty,max=50"`
}

// DisplayAntrianStats contains quick counters for the display screen.
type DisplayAntrianStats struct {
	TotalHariIni int `json:"total_hari_ini"`
	Menunggu     int `json:"menunggu"`
	Selesai      int `json:"selesai"`
}

// DisplayAntrianResponse is the payload returned to the waiting room TV display screen.
type DisplayAntrianResponse struct {
	StatusKlinik    string                 `json:"status_klinik"`
	NamaKlinik      string                 `json:"nama_klinik"`
	AlamatKlinik    string                 `json:"alamat_klinik"`
	RunningText     string                 `json:"running_text"`
	SuaraAktif      bool                   `json:"suara_aktif"`
	ServerTime      string                 `json:"server_time"`
	CurrentCalled   *models.Antrian        `json:"current_called"`
	UpcomingWaiting []models.Antrian       `json:"upcoming_waiting"`
	Stats           DisplayAntrianStats    `json:"stats"`
}

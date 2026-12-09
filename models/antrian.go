package models

import (
	"encoding/json"
	"time"
)

// DateOnly is a date-only type that serializes to "YYYY-MM-DD" in JSON.
type DateOnly struct {
	time.Time
}

func (d DateOnly) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return json.Marshal(nil)
	}
	return json.Marshal(d.Format("2006-01-02"))
}

// Antrian represents the antrian (queue) table.
type Antrian struct {
	ID               int        `json:"id"`
	PasienID         int        `json:"pasien_id"`
	TanggalKunjungan DateOnly   `json:"tanggal_kunjungan"`
	NoAntrian        string     `json:"no_antrian"`
	NoRegistrasi     *string    `json:"no_registrasi,omitempty"`
	LayananNama      *string    `json:"layanan_nama,omitempty"`
	LayananID        *string    `json:"layanan_id,omitempty"`
	JamJanji         *string    `json:"jam_janji,omitempty"`
	JamHadir         *string    `json:"jam_hadir,omitempty"`
	StatusKedatangan string     `json:"status_kedatangan,omitempty"`
	Keluhan          string     `json:"keluhan"`
	Status           string     `json:"status"`
	IsCito           bool       `json:"is_cito"`
	PrioritasAlasan  *string    `json:"prioritas_alasan,omitempty"`
	CatatanPasien    *string    `json:"catatan_pasien,omitempty"`
	AlasanBatal      *string    `json:"alasan_batal,omitempty"`
	DibatalkanOleh   *string    `json:"dibatalkan_oleh,omitempty"`
	CatatanBidan     *string    `json:"catatan_bidan,omitempty"`
	WaktuSelesai     *string    `json:"waktu_selesai,omitempty"`
	IsCalled         bool       `json:"is_called"`
	WaktuPanggil     *time.Time `json:"waktu_panggil,omitempty"`
	PanggilanKe      int        `json:"panggilan_ke"`
	RuangPanggil     string     `json:"ruang_panggil,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	// Joined fields (not in DB, populated by queries)
	NamaPasien     string `json:"nama_pasien,omitempty"`
	NoRM           string `json:"no_rm,omitempty"`
	NIK            string `json:"nik,omitempty"`
	KategoriPasien string `json:"kategori_pasien,omitempty"`
	Umur           int    `json:"umur,omitempty"`
	GolonganDarah  string `json:"golongan_darah,omitempty"`
	RiwayatAlergi  string `json:"riwayat_alergi,omitempty"`
	Alamat         string `json:"alamat,omitempty"`
	NoWa           string `json:"no_wa,omitempty"`
	Email          string `json:"email,omitempty"`
	NamaSuami      string `json:"nama_suami,omitempty"`
	JenisKelamin   string `json:"jenis_kelamin,omitempty"`
	IsHamil        bool   `json:"is_hamil,omitempty"`
}

// WeeklyVisit represents visit count for a day.
type WeeklyVisit struct {
	Tanggal string `json:"tanggal"`
	Hari    string `json:"hari"`
	Jumlah  int    `json:"jumlah"`
}

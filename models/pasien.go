package models

import "time"

// Pasien represents the pasien (patient) table.
type Pasien struct {
	ID                int       `json:"id"`
	UserID            int       `json:"user_id"`
	NoRM              *string   `json:"no_rm"`
	NamaLengkap       string    `json:"nama_lengkap"`
	NIK               *string   `json:"nik"`
	Email             string    `json:"email,omitempty"`
	TanggalLahir      time.Time `json:"tanggal_lahir"`
	JenisKelamin      string    `json:"jenis_kelamin"`
	KategoriPasien    string    `json:"kategori_pasien"`
	Alamat            *string   `json:"alamat"`
	KontakDaruratNama *string   `json:"kontak_darurat_nama"`
	KontakDaruratHp   *string   `json:"kontak_darurat_hp"`
	NamaSuami         *string   `json:"nama_suami"`
	NoWa              string    `json:"no_wa"`
	GolonganDarah     *string   `json:"golongan_darah"`
	RiwayatAlergi     *string   `json:"riwayat_alergi"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	Umur              int       `json:"umur"`
	IsHamil           bool      `json:"is_hamil"`
}

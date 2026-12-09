package dto

// UpdatePasienRequest is the request body for updating patient profile.
type UpdatePasienRequest struct {
	NamaLengkap       string `json:"nama_lengkap" validate:"omitempty,min=3"`
	NIK               string `json:"nik" validate:"omitempty,max=20"`
	TanggalLahir      string `json:"tanggal_lahir" validate:"omitempty"`
	JenisKelamin      string `json:"jenis_kelamin" validate:"omitempty,oneof=perempuan laki-laki Perempuan Laki-laki"`
	KategoriPasien    string `json:"kategori_pasien" validate:"omitempty,oneof=umum bpjs asuransi"`
	Alamat            string `json:"alamat" validate:"omitempty"`
	KontakDaruratNama string `json:"kontak_darurat_nama" validate:"omitempty"`
	KontakDaruratHp   string `json:"kontak_darurat_hp" validate:"omitempty"`
	NamaSuami         string `json:"nama_suami" validate:"omitempty"`
	NoWa              string `json:"no_wa" validate:"omitempty,min=8,max=20"`
	GolonganDarah     string `json:"golongan_darah" validate:"omitempty,max=20"`
	RiwayatAlergi     string `json:"riwayat_alergi" validate:"omitempty"`
}

// CreatePasienByBidanRequest is the request body for bidan manually adding a patient.
type CreatePasienByBidanRequest struct {
	NamaLengkap       string `json:"nama_lengkap" validate:"required,min=3"`
	NIK               string `json:"nik" validate:"omitempty,max=20"`
	TanggalLahir      string `json:"tanggal_lahir" validate:"required"`
	JenisKelamin      string `json:"jenis_kelamin" validate:"required,oneof=perempuan laki-laki Perempuan Laki-laki"`
	KategoriPasien    string `json:"kategori_pasien" validate:"omitempty,oneof=umum bpjs asuransi"`
	Alamat            string `json:"alamat" validate:"omitempty"`
	KontakDaruratNama string `json:"kontak_darurat_nama" validate:"omitempty"`
	KontakDaruratHp   string `json:"kontak_darurat_hp" validate:"omitempty"`
	NamaSuami         string `json:"nama_suami" validate:"omitempty"`
	NoWa              string `json:"no_wa" validate:"required,min=8,max=20"`
	GolonganDarah     string `json:"golongan_darah" validate:"omitempty,max=20"`
	RiwayatAlergi     string `json:"riwayat_alergi" validate:"omitempty"`
}

// KartuDigitalResponse is the data for digital patient ID card / barcode.
type KartuDigitalResponse struct {
	ID             int    `json:"id"`
	NoRM           string `json:"no_rm"`
	NamaLengkap    string `json:"nama_lengkap"`
	NIK            string `json:"nik"`
	TanggalLahir   string `json:"tanggal_lahir"`
	Umur           int    `json:"umur"`
	JenisKelamin   string `json:"jenis_kelamin"`
	GolonganDarah  string `json:"golongan_darah"`
	RiwayatAlergi  string `json:"riwayat_alergi"`
	Alamat         string `json:"alamat"`
	NoWa           string `json:"no_wa"`
	KategoriPasien string `json:"kategori_pasien"`
	TanggalDaftar  string `json:"tanggal_daftar"`
	NamaKlinik     string `json:"nama_klinik"`
	AlamatKlinik   string `json:"alamat_klinik"`
	BarcodeData    string `json:"barcode_data"`
	QRCodeData     string `json:"qr_code_data"`
}

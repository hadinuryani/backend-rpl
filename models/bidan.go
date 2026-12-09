package models

import "time"

// Bidan represents the bidan (midwife) table.
type Bidan struct {
	ID               int       `json:"id"`
	UserID           int       `json:"user_id"`
	NamaLengkap      string    `json:"nama_lengkap"`
	NIK              *string   `json:"nik"`
	NoSTR            *string   `json:"no_str"`
	SIPB             *string   `json:"sipb"`
	NoIBI            *string   `json:"no_ibi"`
	FaskesCode       *string   `json:"faskes_code"`
	Pendidikan       *string   `json:"pendidikan"`
	Institusi        *string   `json:"institusi"`
	TahunLulus       *string   `json:"tahun_lulus"`
	PengalamanTahun  *string   `json:"pengalaman_tahun"`
	Spesialisasi     *string   `json:"spesialisasi"`
	NoWa             *string   `json:"no_wa"`
	NoTeleponDarurat *string   `json:"no_telepon_darurat"`
	AlamatPraktik    *string   `json:"alamat_praktik"`
	Kota             *string   `json:"kota"`
	JamOperasional   *string   `json:"jam_operasional"`
	Bio              *string   `json:"bio"`
	FotoProfil       *string   `json:"foto_profil"`
	Email            string    `json:"email,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

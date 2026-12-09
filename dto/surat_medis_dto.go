package dto

// CreateSuratMedisRequest defines payload to issue a new medical letter.
type CreateSuratMedisRequest struct {
	JenisSurat   string                 `json:"jenis_surat" validate:"required,oneof=skh sks rujukan skl sk_lahir"`
	PasienID     int                    `json:"pasien_id"`
	NoRM         string                 `json:"no_rm"`
	RekamMedisID *int                   `json:"rekam_medis_id" validate:"omitempty"`
	TanggalSurat string                 `json:"tanggal_surat" validate:"required"`
	Keperluan    string                 `json:"keperluan" validate:"required"`
	IsiSurat     map[string]interface{} `json:"isi_surat" validate:"required,min=1"`
}

// UpdateSuratMedisRequest defines payload to update an existing medical letter.
type UpdateSuratMedisRequest struct {
	TanggalSurat string                 `json:"tanggal_surat" validate:"omitempty"`
	Keperluan    string                 `json:"keperluan" validate:"omitempty"`
	IsiSurat     map[string]interface{} `json:"isi_surat" validate:"omitempty"`
}

// LaporanFilterQuery defines date filter for clinic reports
type LaporanFilterQuery struct {
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
}

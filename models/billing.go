package models

import "time"

// TarifLayanan represents clinic service fee master data.
type TarifLayanan struct {
	ID          int       `json:"id"`
	NamaLayanan string    `json:"nama_layanan"`
	Kategori    string    `json:"kategori"`
	Biaya       float64   `json:"biaya"`
	Deskripsi   *string   `json:"deskripsi,omitempty"`
	IsAktif     bool      `json:"is_aktif"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Tagihan represents a visit or manual billing invoice.
type Tagihan struct {
	ID               int        `json:"id"`
	NoInvoice        string     `json:"no_invoice"`
	AntrianID        *int       `json:"antrian_id,omitempty"`
	PasienID         int        `json:"pasien_id"`
	RekamMedisID     *int       `json:"rekam_medis_id,omitempty"`
	TotalLayanan     float64    `json:"total_layanan"`
	TotalObat        float64    `json:"total_obat"`
	TotalTagihan     float64    `json:"total_tagihan"`
	JumlahBayar      float64    `json:"jumlah_bayar"`
	Kembalian        float64    `json:"kembalian"`
	MetodePembayaran string     `json:"metode_pembayaran"`
	StatusPembayaran string     `json:"status_pembayaran"`
	DibayarPada      *time.Time `json:"dibayar_pada,omitempty"`
	Catatan          *string    `json:"catatan,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	// Joined details
	NamaPasien  string        `json:"nama_pasien,omitempty"`
	NoWA        string        `json:"no_wa,omitempty"`
	NoAntrian   string        `json:"no_antrian,omitempty"`
	Items       []TagihanItem `json:"items,omitempty"`
}

// TagihanItem represents individual item (layanan or obat) on an invoice.
type TagihanItem struct {
	ID          int     `json:"id"`
	TagihanID   int     `json:"tagihan_id"`
	JenisItem   string  `json:"jenis_item"` // 'layanan' or 'obat'
	ItemID      *int    `json:"item_id,omitempty"`
	NamaItem    string  `json:"nama_item"`
	Jumlah      int     `json:"jumlah"`
	HargaSatuan float64 `json:"harga_satuan"`
	Subtotal    float64 `json:"subtotal"`
}

// RevenueStats represents clinic revenue metrics for the dashboard.
type RevenueStats struct {
	PendapatanHariIni   float64 `json:"pendapatan_hari_ini"`
	PendapatanBulanIni  float64 `json:"pendapatan_bulan_ini"`
	TagihanLunasCount   int     `json:"tagihan_lunas_count"`
	TagihanPendingCount int     `json:"tagihan_pending_count"`
	NominalPending      float64 `json:"nominal_pending"`
}

package models

import "time"

// TarifLayanan represents clinic service fee master data.
type TarifLayanan struct {
	ID          int       `json:"id"`
	KodeTarif   string    `json:"kode_tarif"`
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
	NoKwitansi       *string    `json:"no_kwitansi,omitempty"`
	AntrianID        *int       `json:"antrian_id,omitempty"`
	PasienID         int        `json:"pasien_id"`
	RekamMedisID     *int       `json:"rekam_medis_id,omitempty"`
	LayananNama      *string    `json:"layanan_nama,omitempty"`
	TotalLayanan     float64    `json:"total_layanan"`
	TotalObat        float64    `json:"total_obat"`
	TotalTagihan     float64    `json:"total_tagihan"`
	JumlahBayar      float64    `json:"jumlah_bayar"`
	Kembalian        float64    `json:"kembalian"`
	MetodePembayaran string     `json:"metode_pembayaran"`
	StatusPembayaran string     `json:"status_pembayaran"`
	DibayarPada      *time.Time `json:"dibayar_pada,omitempty"`
	WaktuBayar       *string    `json:"waktu_bayar,omitempty"`
	EmailTerkirim         bool       `json:"email_terkirim"`
	MidtransOrderID       *string    `json:"midtrans_order_id,omitempty"`
	MidtransTransactionID *string    `json:"midtrans_transaction_id,omitempty"`
	QRISUrl               *string    `json:"qris_url,omitempty"`
	QRISString            *string    `json:"qris_string,omitempty"`
	QRISExpiredAt         *time.Time `json:"qris_expired_at,omitempty"`
	Catatan               *string    `json:"catatan,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	// Joined details
	NamaPasien string        `json:"nama_pasien,omitempty"`
	NoRM       string        `json:"no_rm,omitempty"`
	Email      string        `json:"email,omitempty"`
	NoWA       string        `json:"no_wa,omitempty"`
	NoAntrian  string        `json:"no_antrian,omitempty"`
	Items      []TagihanItem `json:"items,omitempty"`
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
	TotalPemasukan      float64 `json:"total_pemasukan"`
	TotalPengeluaran    float64 `json:"total_pengeluaran"`
	SaldoKasBersih      float64 `json:"saldo_kas_bersih"`
	TagihanLunasCount   int     `json:"tagihan_lunas_count"`
	TagihanPendingCount int     `json:"tagihan_pending_count"`
	NominalPending      float64 `json:"nominal_pending"`
}

// PengeluaranKas represents clinic cashier outgoing expenses.
type PengeluaranKas struct {
	ID              int       `json:"id"`
	BidanID         *int      `json:"bidan_id,omitempty"`
	KodePengeluaran string    `json:"kode_pengeluaran"`
	Tanggal         string    `json:"tanggal"`
	Waktu           string    `json:"waktu"`
	NoBukti         string    `json:"no_bukti"`
	Kategori        string    `json:"kategori"`
	KategoriKey     string    `json:"kategori_key"`
	Deskripsi       string    `json:"deskripsi"`
	Penerima        string    `json:"penerima"`
	Nominal         float64   `json:"nominal"`
	MetodeBayar     string    `json:"metode_bayar"`
	Petugas         string    `json:"petugas"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}

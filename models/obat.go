package models

import "time"

// Obat represents the obat (medicine master data) table.
type Obat struct {
	ID                int        `json:"id"`
	KodeObat          string     `json:"kode_obat"`
	NamaObat          string     `json:"nama_obat"`
	Kategori          *string    `json:"kategori"`
	Satuan            string     `json:"satuan"`
	StokMinimum       int        `json:"stok_minimum"`
	HargaBeli         float64    `json:"harga_beli"`
	HargaJual         float64    `json:"harga_jual"`
	SuhuSimpan        string     `json:"suhu_simpan"`
	JumlahStok        int        `json:"jumlah_stok"`
	TanggalKadaluarsa *time.Time `json:"tanggal_kadaluarsa"`
	BatchNumber       *string    `json:"batch_number,omitempty"`
	StatusStok        string     `json:"status_stok,omitempty"`
	BatasStokKritis   int        `json:"batas_stok_kritis"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

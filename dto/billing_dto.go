package dto

type CreateTarifLayananRequest struct {
	KodeTarif   string  `json:"kode_tarif"`
	NamaLayanan string  `json:"nama_layanan" binding:"required"`
	Kategori    string  `json:"kategori" binding:"required"`
	Biaya       float64 `json:"biaya" binding:"min=0"`
	Deskripsi   string  `json:"deskripsi"`
}

type UpdateTarifLayananRequest struct {
	NamaLayanan string   `json:"nama_layanan"`
	Kategori    string   `json:"kategori"`
	Biaya       *float64 `json:"biaya"`
	Deskripsi   string   `json:"deskripsi"`
	IsAktif     *bool    `json:"is_aktif"`
}

type CreateTagihanItemRequest struct {
	JenisItem   string  `json:"jenis_item" binding:"required,oneof=layanan obat"` // 'layanan' or 'obat'
	ItemID      *int    `json:"item_id"`
	NamaItem    string  `json:"nama_item" binding:"required"`
	Jumlah      int     `json:"jumlah" binding:"required,min=1"`
	HargaSatuan float64 `json:"harga_satuan" binding:"min=0"`
}

type CreateTagihanRequest struct {
	PasienID int                        `json:"pasien_id" binding:"required"`
	AntrianID *int                      `json:"antrian_id"`
	Items    []CreateTagihanItemRequest `json:"items" binding:"required,min=1,dive"`
	Catatan  string                     `json:"catatan"`
}

type BayarTagihanRequest struct {
	MetodePembayaran string  `json:"metode_pembayaran" binding:"required,oneof=tunai qris transfer"` // 'tunai', 'qris', 'transfer'
	JumlahBayar      float64 `json:"jumlah_bayar" binding:"min=0"`
	Catatan          string  `json:"catatan"`
}

type CreatePengeluaranRequest struct {
	Tanggal     string  `json:"tanggal"`
	NoBukti     string  `json:"no_bukti"`
	Kategori    string  `json:"kategori" binding:"required"`
	KategoriKey string  `json:"kategori_key"`
	Deskripsi   string  `json:"deskripsi" binding:"required"`
	Penerima    string  `json:"penerima" binding:"required"`
	Nominal     float64 `json:"nominal" binding:"required,gt=0"`
	MetodeBayar string  `json:"metode_bayar"`
	Petugas     string  `json:"petugas"`
}

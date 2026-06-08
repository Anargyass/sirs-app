package models

// Obat represents the OBAT (medicine) MySQL table.
type Obat struct {
	IDObat         string  `json:"id_obat"          db:"id_obat"`
	NamaObat       string  `json:"nama_obat"        db:"nama_obat"`
	Kategori       string  `json:"kategori"         db:"kategori"`
	Stok           int     `json:"stok"             db:"stok"`
	Satuan         string  `json:"satuan"           db:"satuan"`
	Harga          float64 `json:"harga"            db:"harga"`
	TanggalExpired string  `json:"tanggal_expired"  db:"tanggal_expired"`
}

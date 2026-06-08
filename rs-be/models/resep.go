package models

// Resep represents the RESEP (prescription) MySQL table.
// IDRekamMedis is a plain VARCHAR(24) string holding the MongoDB ObjectID hex.
type Resep struct {
	IDResep      string `json:"id_resep"       db:"id_resep"`
	IDRekamMedis string `json:"id_rekam_medis" db:"id_rekam_medis"`
	IDObat       string `json:"id_obat"        db:"id_obat"`
	Dosis        string `json:"dosis"          db:"dosis"`
	Jumlah       int    `json:"jumlah"         db:"jumlah"`
	AturanPakai  string `json:"aturan_pakai"   db:"aturan_pakai"`
	TanggalResep string `json:"tanggal_resep"  db:"tanggal_resep"`
}

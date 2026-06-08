package models

// Pembayaran represents the PEMBAYARAN (payment) MySQL table.
// IDRekamMedis is a plain VARCHAR(24) string holding the MongoDB ObjectID hex.
type Pembayaran struct {
	IDPembayaran     string  `json:"id_pembayaran"               db:"id_pembayaran"`
	IDPasien         string  `json:"id_pasien"                   db:"id_pasien"`
	IDRekamMedis     string  `json:"id_rekam_medis"              db:"id_rekam_medis"`
	TanggalBayar     string  `json:"tanggal_bayar"               db:"tanggal_bayar"`
	TotalTagihan     float64 `json:"total_tagihan"               db:"total_tagihan"`
	MetodePembayaran *string `json:"metode_pembayaran,omitempty" db:"metode_pembayaran"`
	StatusPembayaran string  `json:"status_pembayaran"           db:"status_pembayaran"`
}

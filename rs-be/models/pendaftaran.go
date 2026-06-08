package models

// Pendaftaran represents the PENDAFTARAN (registration) MySQL table.
type Pendaftaran struct {
	IDPendaftaran     string `json:"id_pendaftaran"      db:"id_pendaftaran"`
	IDPasien          string `json:"id_pasien"           db:"id_pasien"`
	IDDokter          string `json:"id_dokter"           db:"id_dokter"`
	TanggalDaftar     string `json:"tanggal_daftar"      db:"tanggal_daftar"`
	NomorAntrian      int    `json:"nomor_antrian"       db:"nomor_antrian"`
	KeluhanAwal       string `json:"keluhan_awal"        db:"keluhan_awal"`
	StatusPendaftaran string `json:"status_pendaftaran"  db:"status_pendaftaran"`
}

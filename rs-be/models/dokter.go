package models

// Dokter represents the DOKTER (doctor) MySQL table.
type Dokter struct {
	IDDokter      string  `json:"id_dokter"       db:"id_dokter"`
	NamaDokter    string  `json:"nama_dokter"     db:"nama_dokter"`
	Spesialisasi  string  `json:"spesialisasi"    db:"spesialisasi"`
	NoStr         *string `json:"no_str,omitempty"          db:"no_str"`
	NoHp          string  `json:"no_hp"           db:"no_hp"`
	Email         *string `json:"email,omitempty"           db:"email"`
	JadwalPraktik *string `json:"jadwal_praktik,omitempty"  db:"jadwal_praktik"`
}

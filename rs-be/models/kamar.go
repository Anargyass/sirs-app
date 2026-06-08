package models

// Kamar represents the KAMAR (hospital room) MySQL table.
type Kamar struct {
	IDKamar      string  `json:"id_kamar"       db:"id_kamar"`
	NomorKamar   string  `json:"nomor_kamar"    db:"nomor_kamar"`
	KelasKamar   string  `json:"kelas_kamar"    db:"kelas_kamar"`
	Kapasitas    int     `json:"kapasitas"      db:"kapasitas"`
	TarifPerHari float64 `json:"tarif_per_hari" db:"tarif_per_hari"`
	StatusKamar  string  `json:"status_kamar"   db:"status_kamar"`
}

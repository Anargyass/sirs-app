package models

// Pasien represents the PASIEN (patient) MySQL table.
// IDKamar is a nullable pointer — NULL for outpatients.
type Pasien struct {
	IDPasien      string  `json:"id_pasien"               db:"id_pasien"`
	IDKamar       *string `json:"id_kamar,omitempty"      db:"id_kamar"`
	NIK           string  `json:"nik"                     db:"nik"`
	NamaPasien    string  `json:"nama_pasien"             db:"nama_pasien"`
	JenisKelamin  string  `json:"jenis_kelamin"           db:"jenis_kelamin"`
	TanggalLahir  string  `json:"tanggal_lahir"           db:"tanggal_lahir"`
	Alamat        string  `json:"alamat"                  db:"alamat"`
	NoHp          string  `json:"no_hp"                   db:"no_hp"`
	GolonganDarah *string `json:"golongan_darah,omitempty" db:"golongan_darah"`
	Email         *string `json:"email,omitempty"         db:"email"`
	TanggalDaftar string  `json:"tanggal_daftar"          db:"tanggal_daftar"`
}

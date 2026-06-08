package repository

import (
	"database/sql"
	"fmt"

	"github.com/FpSbd/rs-be/models"
)

// PasienRepository defines the contract for PASIEN data access.
type PasienRepository interface {
	FindAll() ([]models.Pasien, error)
	FindByID(id string) (*models.Pasien, error)
	Create(pasien *models.Pasien) error
	Update(pasien *models.Pasien) error
	Delete(id string) error
	AssignKamar(idPasien string, idKamar *string) error
}

type pasienRepository struct {
	db *sql.DB
}

// NewPasienRepository constructs a PasienRepository backed by MySQL.
func NewPasienRepository(db *sql.DB) PasienRepository {
	return &pasienRepository{db: db}
}

const pasienCols = `id_pasien, id_kamar, nik, nama_pasien, jenis_kelamin, tanggal_lahir, alamat, no_hp, golongan_darah, email, tanggal_daftar`

func scanPasien(row interface{ Scan(...any) error }) (models.Pasien, error) {
	var p models.Pasien
	err := row.Scan(
		&p.IDPasien, &p.IDKamar, &p.NIK, &p.NamaPasien,
		&p.JenisKelamin, &p.TanggalLahir, &p.Alamat, &p.NoHp,
		&p.GolonganDarah, &p.Email, &p.TanggalDaftar,
	)
	return p, err
}

func (r *pasienRepository) FindAll() ([]models.Pasien, error) {
	rows, err := r.db.Query(`SELECT ` + pasienCols + ` FROM PASIEN ORDER BY tanggal_daftar DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pasiens []models.Pasien
	for rows.Next() {
		p, err := scanPasien(rows)
		if err != nil {
			return nil, err
		}
		pasiens = append(pasiens, p)
	}
	if pasiens == nil {
		pasiens = []models.Pasien{}
	}
	return pasiens, nil
}

func (r *pasienRepository) FindByID(id string) (*models.Pasien, error) {
	row := r.db.QueryRow(`SELECT `+pasienCols+` FROM PASIEN WHERE id_pasien = ?`, id)
	p, err := scanPasien(row)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("pasien with id %s not found", id)
	}
	return &p, err
}

func (r *pasienRepository) Create(pasien *models.Pasien) error {
	query := `INSERT INTO PASIEN (id_pasien, id_kamar, nik, nama_pasien, jenis_kelamin, tanggal_lahir, alamat, no_hp, golongan_darah, email) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query,
		pasien.IDPasien, pasien.IDKamar, pasien.NIK, pasien.NamaPasien,
		pasien.JenisKelamin, pasien.TanggalLahir, pasien.Alamat, pasien.NoHp,
		pasien.GolonganDarah, pasien.Email,
	)
	return err
}

func (r *pasienRepository) Update(pasien *models.Pasien) error {
	query := `UPDATE PASIEN SET nik=?, nama_pasien=?, jenis_kelamin=?, tanggal_lahir=?, alamat=?, no_hp=?, golongan_darah=?, email=? WHERE id_pasien=?`
	_, err := r.db.Exec(query,
		pasien.NIK, pasien.NamaPasien, pasien.JenisKelamin, pasien.TanggalLahir,
		pasien.Alamat, pasien.NoHp, pasien.GolonganDarah, pasien.Email, pasien.IDPasien,
	)
	return err
}

func (r *pasienRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM PASIEN WHERE id_pasien = ?`, id)
	return err
}

// AssignKamar updates PASIEN.id_kamar. Pass nil to remove room assignment.
func (r *pasienRepository) AssignKamar(idPasien string, idKamar *string) error {
	_, err := r.db.Exec(`UPDATE PASIEN SET id_kamar = ? WHERE id_pasien = ?`, idKamar, idPasien)
	return err
}

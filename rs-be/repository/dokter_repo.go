package repository

import (
	"database/sql"
	"fmt"

	"github.com/FpSbd/rs-be/models"
)

// DokterRepository defines the contract for DOKTER data access.
type DokterRepository interface {
	FindAll() ([]models.Dokter, error)
	FindByID(id string) (*models.Dokter, error)
	Create(dokter *models.Dokter) error
	Update(dokter *models.Dokter) error
	Delete(id string) error
}

type dokterRepository struct {
	db *sql.DB
}

// NewDokterRepository constructs a DokterRepository backed by MySQL.
func NewDokterRepository(db *sql.DB) DokterRepository {
	return &dokterRepository{db: db}
}

const dokterCols = `id_dokter, nama_dokter, spesialisasi, no_str, no_hp, email, jadwal_praktik`

func scanDokter(row interface{ Scan(...any) error }) (models.Dokter, error) {
	var d models.Dokter
	err := row.Scan(&d.IDDokter, &d.NamaDokter, &d.Spesialisasi, &d.NoStr, &d.NoHp, &d.Email, &d.JadwalPraktik)
	return d, err
}

func (r *dokterRepository) FindAll() ([]models.Dokter, error) {
	rows, err := r.db.Query(`SELECT ` + dokterCols + ` FROM DOKTER ORDER BY nama_dokter`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dokters []models.Dokter
	for rows.Next() {
		d, err := scanDokter(rows)
		if err != nil {
			return nil, err
		}
		dokters = append(dokters, d)
	}
	if dokters == nil {
		dokters = []models.Dokter{}
	}
	return dokters, nil
}

func (r *dokterRepository) FindByID(id string) (*models.Dokter, error) {
	row := r.db.QueryRow(`SELECT `+dokterCols+` FROM DOKTER WHERE id_dokter = ?`, id)
	d, err := scanDokter(row)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("dokter with id %s not found", id)
	}
	return &d, err
}

func (r *dokterRepository) Create(dokter *models.Dokter) error {
	query := `INSERT INTO DOKTER (id_dokter, nama_dokter, spesialisasi, no_str, no_hp, email, jadwal_praktik) VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query, dokter.IDDokter, dokter.NamaDokter, dokter.Spesialisasi, dokter.NoStr, dokter.NoHp, dokter.Email, dokter.JadwalPraktik)
	return err
}

func (r *dokterRepository) Update(dokter *models.Dokter) error {
	query := `UPDATE DOKTER SET nama_dokter=?, spesialisasi=?, no_str=?, no_hp=?, email=?, jadwal_praktik=? WHERE id_dokter=?`
	_, err := r.db.Exec(query, dokter.NamaDokter, dokter.Spesialisasi, dokter.NoStr, dokter.NoHp, dokter.Email, dokter.JadwalPraktik, dokter.IDDokter)
	return err
}

func (r *dokterRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM DOKTER WHERE id_dokter = ?`, id)
	return err
}
